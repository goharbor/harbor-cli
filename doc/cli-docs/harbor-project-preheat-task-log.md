---
title: harbor project preheat task log
weight: 25
---
## harbor project preheat task log

### Description

##### Print the log of a preheat task

### Synopsis

Print the task log as plain text by default. CSV output includes the task ID and log in one record. CSV prefixes logs that could be interpreted as spreadsheet formulas with 'log: '.

```sh
harbor project preheat task log [PROJECT] [POLICY] [EXECUTION_ID] [TASK_ID] [flags]
```

### Examples

```sh
  harbor project preheat task log library warm-cache 42 17
```

### Options

```sh
  -h, --help[=true|false]   help for log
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

