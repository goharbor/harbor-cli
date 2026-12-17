---
title: harbor gc
weight: 50
---
## harbor gc

### Description

##### Manage garbage collection (admin only)

### Synopsis

Manage Harbor garbage collection, which removes blobs that no artifact references anymore.
This requires system admin privileges.

### Options

```sh
  -h, --help[=true|false]   help for gc
```

### Options inherited from parent commands

```sh
  -c, --config string          config file (default is $HOME/.config/harbor-cli/config.yaml)
  -l, --log-format string      Output format for logging. One of: json|text (default "text")
  -o, --output-format string   Output format. One of: json|yaml|csv
  -v, --verbose[=true|false]   verbose output
```

### SEE ALSO

* [harbor](harbor.md)	 - Official Harbor CLI
* [harbor gc history](harbor-gc-history.md)	 - List garbage collection runs

