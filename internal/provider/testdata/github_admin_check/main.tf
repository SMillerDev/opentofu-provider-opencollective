# Checks whether the admins of a collective match a list of GitHub users.
# Admins are matched through the GITHUB links on their Open Collective
# profile, or by their Open Collective slug if they have no GitHub link.
# Matching is case-insensitive.
#
# Used by TestAccCollectiveMembersDataSource_githubAdminCheck. There is no
# terraform or provider block: the test harness supplies the provider, and
# the defaults (public API, no token) are enough.

variable "collective_slug" {
  type        = string
  description = "Slug of the collective, e.g. babel."
}

variable "github_users" {
  type        = list(string)
  description = "GitHub account names that should be the collective's admins."
}

data "opencollective_collective" "this" {
  slug = var.collective_slug
}

data "opencollective_collective_members" "admins" {
  collective_id = data.opencollective_collective.this.id
  roles         = ["ADMIN"]
}

locals {
  expected = toset([for a in var.github_users : lower(trimprefix(a, "@"))])

  # The GitHub accounts linked from each admin's profile. Links can point at a
  # user, an org or a repo; the first path segment is the account.
  linked_github = [
    for m in data.opencollective_collective_members.admins.members : toset(compact([
      for l in coalesce(m.social_links, []) :
      lower(try(regex("github\\.com/([^/?#]+)", l.url)[0], ""))
      if l.type == "GITHUB"
    ]))
  ]

  # One entry per admin. github holds the names compared against the list: the
  # linked accounts, or else the lowercased slug. Hidden (deleted) accounts
  # have neither and cannot match.
  admins = [
    for i, m in data.opencollective_collective_members.admins.members : {
      slug       = coalesce(m.member_slug, "<hidden account>")
      status     = m.status
      matched_by = length(local.linked_github[i]) > 0 ? "github link" : (m.member_slug != null ? "slug" : "none")
      github = (
        length(local.linked_github[i]) > 0 ? local.linked_github[i] :
        m.member_slug != null ? toset([lower(m.member_slug)]) : toset([])
      )
    }
  ]

  admin_github = toset(flatten([for a in local.admins : a.github]))

  missing_admins      = sort(setsubtract(local.expected, local.admin_github))
  unexpected_admins   = sort([for a in local.admins : a.slug if length(setintersection(a.github, local.expected)) == 0])
  slug_matched_admins = sort([for a in local.admins : a.slug if a.matched_by == "slug" && length(setintersection(a.github, local.expected)) > 0])
  pending_admins      = sort([for a in local.admins : a.slug if a.status == "INVITED"])
}

check "admins_match_github_accounts" {
  assert {
    condition     = length(local.missing_admins) == 0
    error_message = "These GitHub accounts match no admin, by GitHub link or slug: ${join(", ", local.missing_admins)}"
  }

  assert {
    condition     = length(local.unexpected_admins) == 0
    error_message = "These admins match no account in the list, by GitHub link or (without one) by slug: ${join(", ", local.unexpected_admins)}"
  }
}

output "admins" {
  description = "Every admin, the names compared against the list, and whether those come from GitHub links or the slug."
  value       = [for a in local.admins : { slug = a.slug, status = a.status, matched_by = a.matched_by, github = sort(a.github) }]
}

output "missing_admins" {
  description = "GitHub accounts from the list that match no admin."
  value       = local.missing_admins
}

output "unexpected_admins" {
  description = "Admins that match no account in the list."
  value       = local.unexpected_admins
}

output "slug_matched_admins" {
  description = "Admins without a GitHub link that matched by slug. Check these are really the same people."
  value       = local.slug_matched_admins
}

output "pending_admins" {
  description = "Admins whose invitation is still pending (only visible with an admin token)."
  value       = local.pending_admins
}
