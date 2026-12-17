---
title: harbor project member view
weight: 90
---
## harbor project member view

### Description

##### view member in a project

### Synopsis

view member details in a project by member ID

```sh
harbor project member view [projectName] [memberID] [flags]
```

### Examples

```sh
  harbor project member view my-project 5
  harbor project member view my-project --wide
```

### Options

```sh
  -h, --help[=true|false]   help for view
      --id[=true|false]     parses projectName as an ID
      --wide[=true|false]   show extended member details
```

### Options inherited from parent commands

```sh
  -c, --config string          config file (default is $HOME/.config/harbor-cli/config.yaml)
  -l, --log-format string      Output format for logging. One of: json|text (default "text")
  -o, --output-format string   Output format. One of: json|yaml|csv
  -v, --verbose[=true|false]   verbose output
```

### SEE ALSO

* [harbor project member](harbor-project-member.md)	 - Manage members in a Project

