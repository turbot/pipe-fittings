# Review rules for turbot/pipe-fittings

# Judgement for pipe-fittings

- A new read of a path that mod or config content names goes through the `permitted_paths` package (`Check` before it opens the path, `Filter` on a listing), so `<APP>_PERMITTED_ROOT_PATHS` limits it.
