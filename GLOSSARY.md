# RowFerry

RowFerry moves records between databases on a recurring schedule and can transform values along the way.

## Language

**Transfer**:
A recurring configuration for moving records from one source table to one destination table using explicit **Column Mappings** and a **Write Mode**.

**Run**:
One execution of a **Transfer**.

**Column Mapping**:
A pairing of a source column and a destination column, with an optional transformation of the source value.

**Write Mode**:
The rule a **Transfer** uses to apply records to its destination: insert or update by key, or append new copies.
