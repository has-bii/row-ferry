# RowFerry

RowFerry is a database integration app for moving records between tables on a recurring schedule. A Transfer defines which columns to copy, how to transform their values, and whether to insert or update records by key or append new copies.

The first planned integration is PostgreSQL to PostgreSQL. The current scaffold does not connect to databases or execute Transfers.

- [Backend](backend/README.md): The API behind RowFerry. It currently exposes a health endpoint.
- [Frontend](frontend/README.md): The web app, with sign-in and pages for managing users, connections and projects.
