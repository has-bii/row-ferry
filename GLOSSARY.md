# RowFerry

RowFerry moves records between databases on a recurring schedule and can transform values along the way.

## Language

**User**:
A person who signs in to RowFerry with their email and password. Every User can access every **Project**. Users cannot sign themselves up. An **Admin** creates and deletes them. A User's email is fixed when they are created and never changes.

**Session**:
Proof that a **User** has signed in. A Session ends exactly 24 hours after sign-in, or earlier when the User signs out. Deleting a User ends all of their Sessions. Changing a User's password, by an Admin or by the User themselves, does not end any Session.

**Role**:
What a **User** is allowed to manage. A User is either an **Admin** or a **Member**.

**Admin**:
A **User** who manages other Users: creates and deletes them, changes their name and **Role**, and sets their password. An Admin cannot manage themselves this way. The first Admin is created when RowFerry is installed. There is always at least one Admin.

**Member**:
A **User** who is not an **Admin**.

**Project**:
A named grouping that owns a set of **Transfers**.

**Connection**:
The details and credentials RowFerry uses to reach one database. A Connection is either private to one **Project** or public to all Projects.

**Connector**:
The adapter RowFerry uses to read from and write to a **Connection**'s database. PostgreSQL is the first Connector.

**Transfer**:
A recurring configuration, owned by one **Project**, for moving records from a table in a source **Connection** to a table in a destination **Connection** using explicit **Column Mappings** and a **Write Mode**. A paused Transfer starts no scheduled **Runs**.

**Run**:
One execution of a **Transfer**. A Run is triggered by its schedule or by a **User**. A Run succeeds, fails, or is skipped when the Transfer's previous Run is still in progress. A Run either writes all of its records or none of them.

**Failing Transfer**:
A **Transfer** whose most recent finished **Run** failed. It stops being failing when its next Run succeeds.

**Column Mapping**:
A pairing of a source column and a destination column, with an optional transformation of the source value.

**Write Mode**:
The rule a **Transfer** uses to apply records to its destination: insert or update by key, or append new copies.
