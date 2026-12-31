---
title: harbor tag immutable
weight: 25
---
## harbor tag immutable

### Description

##### Manage Immutability rules in the project

### Synopsis

Manage Immutability rules in the project in Harbor

### Examples

```sh
harbor tag immutable
```

### Options

```sh
  -h, --help[=true|false]   help for immutable
```

### Options inherited from parent commands

```sh
  -c, --config string          config file (default is $HOME/.config/harbor-cli/config.yaml)
  -l, --log-format string      Output format for logging. One of: json|text (default "text")
  -o, --output-format string   Output format. One of: json|yaml|csv
  -v, --verbose[=true|false]   verbose output
```

### SEE ALSO

* [harbor tag](harbor-tag.md)	 - Manage tags in Harbor registry
* [harbor tag immutable create](harbor-tag-immutable-create.md)	 - create immutable tag rule
* [harbor tag immutable delete](harbor-tag-immutable-delete.md)	 - delete immutable rule
* [harbor tag immutable list](harbor-tag-immutable-list.md)	 - Display all immutable tag rules for a project
* [harbor tag immutable update](harbor-tag-immutable-update.md)	 - Update an immutable tag rule

