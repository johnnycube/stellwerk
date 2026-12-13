# Recipes

The recipes are on the website: **[stellwerk.johanneskueber.com/docs/recipes](https://stellwerk.johanneskueber.com/docs/recipes/)**. Their source is in [`site/content/docs/recipes`](../../site/content/docs/recipes).

A new recipe is a new page there. Say what to enter in the app, show the part for `stellwerk.yaml` in a block that starts with `# stellwerk.yaml`, and add `tests:` with a payload the app sends. `go test -tags goolm ./internal/bootstrap` checks every such block and runs its tests.
