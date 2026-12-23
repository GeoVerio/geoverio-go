# GeoVerio for Go

Go 1.20+. Set GEOVERIO_API_KEY on your server. With tag v0.1.1 available, run `go get github.com/GeoVerio/geoverio-go@v0.1.1`.

```go
import (
    "context"
    "github.com/GeoVerio/geoverio-go"
)

func lookup(ctx context.Context) (geoverio.Report, error) {
    client, err := geoverio.NewClient("", 0)
    if err != nil { return nil, err }
    return client.IP(ctx, "8.8.8.8")
}
```

Reuse the client for Autocomplete(ctx, "100 Main St"), Tax(ctx, "95928") and Paycheck(ctx, 2000, "TX"). NewClient accepts an explicit key and timeout. Empty key uses the environment and zero timeout selects eight seconds. Reports are JSON objects. Use errors.As with *geoverio.APIError for HTTP status failures. Run `go test ./...` for offline tests.

[API documentation](https://www.geoverio.com/docs)

## License

Version 0.1.1 is distributed under the [MIT License](LICENSE).
