data "opencollective_collective" "babel" {
  slug = "babel"
}

# Every member of the collective, whatever their role
data "opencollective_collective_members" "all" {
  collective_id = data.opencollective_collective.babel.id
}

# Only the collective's team
data "opencollective_collective_members" "team" {
  collective_id = data.opencollective_collective.babel.id
  roles         = ["ADMIN", "MEMBER", "ACCOUNTANT"]
}

output "team_slugs" {
  value = [for m in data.opencollective_collective_members.team.members : m.member_slug]
}
