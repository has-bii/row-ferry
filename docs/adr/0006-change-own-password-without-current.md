# A User changes their own password without the current one

`POST /auth/password` lets any signed-in **User** set a new password with only `{ "password" }`. It does not ask for the current password and leaves every **Session** open, including other devices. We accept that a stolen or unattended Session cookie can be used to take over the account, because Sessions last at most 24 hours and an **Admin** can set the password back.

## Considered Options

- **Require the current password**: rejected to keep the flow to one field.
- **End the User's other Sessions on change**: rejected, along with the query that did this. Without it, a password change does not sign out someone else who holds a Session.
