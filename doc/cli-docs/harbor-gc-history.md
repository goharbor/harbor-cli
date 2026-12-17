---
title: harbor gc history
weight: 55
---
## harbor gc history

### Description

##### List garbage collection runs

### Synopsis

List past and running garbage collection jobs with their status and parameters.

```sh
harbor gc history [flags]
```

### Examples

```sh
  harbor gc history
  harbor gc history --page 2 --page-size 10
  harbor gc history --sort -creation_time
  harbor gc history --output-format json
```

### Options

```sh
  -h, --help[=true|false]   help for history
      --page int            Page number (default 1)
      --page-size int       Size of per page (0 to fetch all)
      --sort string         Sort the runs by a field, prefix with - for descending (e.g. -creation_time)
```

### Options inherited from parent commands

```sh
  -c, --config string          config file (default is $HOME/.config/harbor-cli/config.yaml)
  -l, --log-format string      Output format for logging. One of: json|text (default "text")
  -o, --output-format string   Output format. One of: json|yaml|csv
  -v, --verbose[=true|false]   verbose output
```

### SEE ALSO

* [harbor gc](harbor-gc.md)	 - Manage garbage collection (admin only)

