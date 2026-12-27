// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"regexp"
	"testing"

	"github.com/SMillerDev/opentofu-provider-opencollective/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func expectListedMember(name string, i int, attr string, v knownvalue.Check) statecheck.StateCheck {
	return statecheck.ExpectKnownValue("data.opencollective_collective_members."+name,
		tfjsonpath.New("members").AtSliceIndex(i).AtMapKey(attr), v)
}

func expectMemberCount(name string, n int) statecheck.StateCheck {
	return statecheck.ExpectKnownValue("data.opencollective_collective_members."+name,
		tfjsonpath.New("members"), knownvalue.ListSizeExact(n))
}

func TestAccCollectiveMembersDataSource(t *testing.T) {
	api := newFakeAPI(t)
	config := memberConfig(api, `role = "ADMIN"`) + `
data "opencollective_collective_members" "all" {
  collective_id = opencollective_collective.test.id
  depends_on    = [opencollective_collective_member.test]
}

data "opencollective_collective_members" "admins" {
  collective_id = opencollective_collective.test.id
  roles         = ["ADMIN"]
  depends_on    = [opencollective_collective_member.test]
}

data "opencollective_collective_members" "backers" {
  collective_id = opencollective_collective.test.id
  roles         = ["BACKER"]
  depends_on    = [opencollective_collective_member.test]
}
`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Pending invitations are listed to admins.
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					expectMemberCount("all", 1),
					expectListedMember("all", 0, "id", knownvalue.NotNull()),
					expectListedMember("all", 0, "status", knownvalue.StringExact("INVITED")),
					expectListedMember("all", 0, "role", knownvalue.StringExact("ADMIN")),
					expectListedMember("all", 0, "member_slug", knownvalue.StringExact("jane")),
					expectListedMember("all", 0, "member_account_id", knownvalue.StringExact("acct-jane")),
					expectListedMember("all", 0, "member_name", knownvalue.StringExact("Name of jane")),
					expectListedMember("all", 0, "member_type", knownvalue.StringExact("INDIVIDUAL")),
					expectListedMember("all", 0, "description", knownvalue.Null()),
					expectListedMember("all", 0, "social_links", knownvalue.ListExact([]knownvalue.Check{})),
					expectMemberCount("admins", 1),
					expectMemberCount("backers", 0),
				},
			},
			// More members than fit on one page.
			{
				PreConfig: func() {
					api.acceptInvitation("jane")
					api.setSocialLinks("jane",
						client.SocialLink{Type: "GITHUB", URL: "https://github.com/jane"},
						client.SocialLink{Type: "WEBSITE", URL: "https://jane.example"})
					api.addActiveMembers("team-project", 1001)
					api.hideAccount("filler-1000")
				},
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					expectMemberCount("all", 1002),
					expectListedMember("all", 0, "member_slug", knownvalue.StringExact("jane")),
					expectListedMember("all", 0, "status", knownvalue.StringExact("ACTIVE")),
					expectListedMember("all", 0, "since", knownvalue.NotNull()),
					expectListedMember("all", 0, "social_links", knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"type": knownvalue.StringExact("GITHUB"), "url": knownvalue.StringExact("https://github.com/jane"),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"type": knownvalue.StringExact("WEBSITE"), "url": knownvalue.StringExact("https://jane.example"),
						}),
					})),
					expectListedMember("all", 1000, "member_slug", knownvalue.StringExact("filler-999")),
					// A deleted account keeps its membership but loses its details.
					expectListedMember("all", 1001, "id", knownvalue.NotNull()),
					expectListedMember("all", 1001, "role", knownvalue.StringExact("MEMBER")),
					expectListedMember("all", 1001, "status", knownvalue.StringExact("ACTIVE")),
					expectListedMember("all", 1001, "member_account_id", knownvalue.Null()),
					expectListedMember("all", 1001, "member_slug", knownvalue.Null()),
					expectListedMember("all", 1001, "member_name", knownvalue.Null()),
					expectListedMember("all", 1001, "member_type", knownvalue.Null()),
					expectListedMember("all", 1001, "social_links", knownvalue.Null()),
					expectMemberCount("admins", 1),
					expectMemberCount("backers", 0),
				},
			},
		},
	})
}

func TestAccCollectiveMembersDataSource_notFound(t *testing.T) {
	api := newFakeAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: api.providerConfig() + `
data "opencollective_collective_members" "test" {
  collective_id = "does-not-exist"
}
`,
				ExpectError: regexp.MustCompile(`Collective not found`),
			},
		},
	})
}

func TestAccCollectiveMembersDataSource_validation(t *testing.T) {
	api := newFakeAPI(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: api.providerConfig() + `
data "opencollective_collective_members" "test" {
  collective_id = "x"
  roles         = ["FOLLOWER"]
}
`,
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				Config: api.providerConfig() + `
data "opencollective_collective_members" "test" {
  collective_id = "x"
  roles         = []
}
`,
				ExpectError: regexp.MustCompile(`set must contain at least 1`),
			},
		},
	})
}

// TestAccCollectiveMembersDataSource_live runs against the public Open
// Collective API.
func TestAccCollectiveMembersDataSource_live(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "opencollective_collective_members" "hosts" {
  collective_id = "` + babelCollectiveID + `"
  roles         = ["HOST"]
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					expectMemberCount("hosts", 1),
					expectListedMember("hosts", 0, "member_slug", knownvalue.StringExact("opensource")),
					expectListedMember("hosts", 0, "member_type", knownvalue.StringExact("ORGANIZATION")),
					expectListedMember("hosts", 0, "status", knownvalue.StringExact("ACTIVE")),
					expectListedMember("hosts", 0, "social_links", knownvalue.NotNull()),
				},
			},
		},
	})
}

func adminCheckOutput(name string, v knownvalue.Check) statecheck.StateCheck {
	return statecheck.ExpectKnownOutputValue(name, v)
}

func stringList(values ...string) knownvalue.Check {
	checks := make([]knownvalue.Check, 0, len(values))
	for _, v := range values {
		checks = append(checks, knownvalue.StringExact(v))
	}

	return knownvalue.ListExact(checks)
}

func checkedAdmin(slug, matchedBy, github string) knownvalue.Check {
	return knownvalue.ObjectExact(map[string]knownvalue.Check{
		"slug":       knownvalue.StringExact(slug),
		"status":     knownvalue.StringExact("ACTIVE"),
		"matched_by": knownvalue.StringExact(matchedBy),
		"github":     stringList(github),
	})
}

// TestAccCollectiveMembersDataSource_githubAdminCheck runs the configuration
// in testdata/github_admin_check, which matches a collective's admins against
// GitHub users, against the public Open Collective API. The expectations track
// Babel's admins as of 2026-12-27 and need updating if they change.
func TestAccCollectiveMembersDataSource_githubAdminCheck(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Partial list: one admin matched by GitHub link, one by slug
			// despite different case, one user that is not an admin.
			{
				ConfigDirectory: config.StaticDirectory("testdata/github_admin_check"),
				ConfigVariables: config.Variables{
					"collective_slug": config.StringVariable("babel"),
					"github_users": config.ListVariable(
						config.StringVariable("nicolo-ribaudo"),
						config.StringVariable("Junliang-Huang"),
						config.StringVariable("not-an-admin-xyz"),
					),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					adminCheckOutput("admins", knownvalue.ListExact([]knownvalue.Check{
						checkedAdmin("existentialism", "github link", "existentialism"),
						checkedAdmin("nicoloribaudo", "github link", "nicolo-ribaudo"),
						checkedAdmin("junliang-huang", "slug", "junliang-huang"),
						checkedAdmin("liuxingbaoyu", "slug", "liuxingbaoyu"),
					})),
					adminCheckOutput("missing_admins", stringList("not-an-admin-xyz")),
					adminCheckOutput("unexpected_admins", stringList("existentialism", "liuxingbaoyu")),
					adminCheckOutput("slug_matched_admins", stringList("junliang-huang")),
					adminCheckOutput("pending_admins", stringList()),
				},
			},
			// Every admin listed, with a leading @ and mixed case: full match.
			{
				ConfigDirectory: config.StaticDirectory("testdata/github_admin_check"),
				ConfigVariables: config.Variables{
					"collective_slug": config.StringVariable("babel"),
					"github_users": config.ListVariable(
						config.StringVariable("@Existentialism"),
						config.StringVariable("nicolo-ribaudo"),
						config.StringVariable("junliang-huang"),
						config.StringVariable("liuxingbaoyu"),
					),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					adminCheckOutput("missing_admins", stringList()),
					adminCheckOutput("unexpected_admins", stringList()),
					adminCheckOutput("slug_matched_admins", stringList("junliang-huang", "liuxingbaoyu")),
				},
			},
		},
	})
}
