[![PkgGoDev](https://pkg.go.dev/badge/meteomatics/go-meteomatics)](https://pkg.go.dev/github.com/meteomatics/go-meteomatics)
[![Coverage Status](https://coveralls.io/repos/github/meteomatics/go-meteomatics/badge.svg)](https://coveralls.io/github/meteomatics/go-meteomatics)

[![logo](https://static.meteomatics.com/meteomatics-logo.png)](http://www.meteomatics.com "Meteomatics - Your Experts in Weather Data Processing")

GO connector to the [Meteomatics Weather API](https://www.meteomatics.com/en/api/overview/ "Documentation Overview")
===================================================================================

## Key features

* Idomatic Go API.
* Support for CSV, JSON, and PNG requests.
* Support for GET and POST requests.
* Support for Basic and Bearer auth.
* Support for all location types.
* Support for all parameters.
* Support for all time types.
* Support for `context`.
* Support for Go modules.
* Well tested.

## Example

```go
func ExampleNewClient_simple() {
	client := meteomatics.NewClient(
		meteomatics.WithBasicAuth(
			os.Getenv("METEOMATICS_USERNAME"),
			os.Getenv("METEOMATICS_PASSWORD"),
		),
	)

	cr, err := client.RequestCSV(
		context.Background(),
		meteomatics.TimeSlice{
			meteomatics.TimeNow,
			meteomatics.NowOffset(1 * time.Hour),
		},
		meteomatics.Parameter{
			Name:  meteomatics.ParameterTemperature,
			Level: meteomatics.LevelMeters(2),
			Units: meteomatics.UnitsCelsius,
		},
		meteomatics.Postal{
			CountryCode: "CH",
			ZIPCode:     "9000",
		},
		&meteomatics.RequestOptions{},
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(cr.Parameters)
	for _, row := range cr.Rows {
		fmt.Println(row.ValidDate)
		fmt.Println(row.Values)
	}
}
```

## License

MIT
