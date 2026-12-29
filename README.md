# go-dynamic-feature-flag

## Installation

```
go get github.com/alexfilus/go-dynamic-feature-flag/cmd/genff
```

## Usage

genff -cfg_path=./internal/parser/example.yaml

The `-cfg_path` flag should reference a YAML configuration file.

### Configuration

```yaml
project_name: my-service
pkg_path: internal/orders/cfg
pkg_name: cfg
output_file: orders_cfg.go
redis_namespace: orders                         # optional, pkg_name by default
error_wrapper: my-service/pkg/errwrapper        # optional
error_wrapper_type: without_message             # with_message or without_message
bool_vars:
  newCheckoutEnabled: false
```

Redis keys have the form `project_name:redis_namespace:variable`. `string_vars`, `duration_vars`,
`int_vars` and `bool_vars` are supported.

The generated file is self-contained, needs Go 1.19 or newer and is safe for concurrent use.
