# API Proto files

## Add a proto template

```bash
kratos proto add api/bff-admin/v1/server.proto
```

## Generate the proto code

```bash
kratos proto client api/bff-admin/v1/server.proto
```

## Generate the source code of service by proto file

```bash
kratos proto server api/bff-admin/v1/server.proto -t internal/service
```
