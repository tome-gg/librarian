# DSU validator

Source: `protocol/v1/librarian/validator/training-dsu-validator.go`

## Supported validations

1. Tome.gg training YAML format
2. Tome.gg training definition and meta format matching (training YAML format definition matching, and meta format [i.e. DSU] definition matching)
3. Warning for empty training set
4. Required fields (`id`, `doing_today`, `done_yesterday`)
5. Only one DSU report per calendar day across all files in a validation run.
   The day is taken from each report's `datetime` in its own time zone.
