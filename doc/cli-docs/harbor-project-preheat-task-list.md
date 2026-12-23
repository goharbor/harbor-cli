---
title: harbor project preheat task list
weight: 25
---
## harbor project preheat task list

### Description

##### List the artifact tasks of a preheat execution

```sh
harbor project preheat task list [PROJECT] [POLICY] [EXECUTION_ID] [flags]
```

### Examples

```sh
  harbor project preheat task list library warm-cache 42 --sort=-id
```

### Options

```sh
  -h, --help[=true|false]   help for list
      --page int            Page number (default 1)
      --page-size int       Tasks per page (1-100) (default 10)
  -q, --query string        Filter tasks with a Harbor query
      --sort string         Sort tasks by field
```

### Options inherited from parent commands

```sh
  -c, --config string          config file (default is $HOME/.config/harbor-cli/config.yaml)
      --id[=true|false]        Use a project ID instead of a project name
  -l, --log-format string      Output format for logging. One of: json|text (default "text")
  -o, --output-format string   Output format. One of: json|yaml|csv
  -v, --verbose[=true|false]   verbose output
```

### SEE ALSO

* [harbor project preheat task](harbor-project-preheat-task.md)	 - Inspect the tasks of a preheat execution

