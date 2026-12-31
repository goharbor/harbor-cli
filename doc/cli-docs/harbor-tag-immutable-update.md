---
title: harbor tag immutable update
weight: 80
---
## harbor tag immutable update

### Description

##### Update an immutable tag rule

### Synopsis

Select a rule by ID or choose it interactively. Edit the first tag and repository selectors. Additional selectors are preserved. Omit edit flags to open the form.

```sh
harbor tag immutable update [PROJECT_NAME] [flags]
```

### Examples

```sh
  harbor tag immutable update my-project
  harbor tag immutable update 2024 --id 7 --tag-pattern "release-*"
```

### Options

```sh
  -h, --help[=true|false]        help for update
      --id int                   Rule ID (choose interactively if omitted)
      --repo-decoration string   Repository matching mode (repoMatches or repoExcludes)
      --repo-pattern string      First repository pattern
      --tag-decoration string    Tag matching mode (matches or excludes)
      --tag-pattern string       First tag pattern
```

### Options inherited from parent commands

```sh
  -c, --config string          config file (default is $HOME/.config/harbor-cli/config.yaml)
  -l, --log-format string      Output format for logging. One of: json|text (default "text")
  -o, --output-format string   Output format. One of: json|yaml|csv
  -v, --verbose[=true|false]   verbose output
```

### SEE ALSO

* [harbor tag immutable](harbor-tag-immutable.md)	 - Manage Immutability rules in the project
