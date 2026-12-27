## 0.1.0 (Unreleased)

FEATURES:

* **New Resource:** `opencollective_collective` to create, update, archive or delete a collective, set its tags, currency and social links, and apply to a fiscal host
* **New Resource:** `opencollective_collective_member` to invite and manage collective admins, core contributors and accountants, tracking whether each invitation is pending or accepted
* **New Data Source:** `opencollective_collective` to look up a collective by ID, slug or GitHub handle
* **New Data Source:** `opencollective_collective_members` to list every member of a collective (team, backers, host and so on), optionally filtered by role, including pending invitations when authenticated as an admin
* provider: authenticate with a personal token (`personal_token` or `OPENCOLLECTIVE_PERSONAL_TOKEN`) and set a custom API endpoint (`endpoint` or `OPENCOLLECTIVE_ENDPOINT`)
* Both resources support import: collectives by public ID or slug, members as `<collective>/<member slug>`
