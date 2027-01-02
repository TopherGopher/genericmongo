module github.com/tophergopher/genericmongo/integration

go 1.26.12

require (
	github.com/stretchr/testify v1.12.1
	github.com/tophergopher/dbtest/mongotest v0.3.0
	github.com/tophergopher/genericmongo v0.0.0
	github.com/tophergopher/genericmongo/driverv2 v0.0.0
	go.mongodb.org/mongo-driver v1.17.10
	go.mongodb.org/mongo-driver/v2 v2.11.0
)

require (
	github.com/golang/snappy v0.0.4 // indirect
	github.com/klauspost/compress v1.20.3 // indirect
	github.com/montanaflynn/stats v0.7.1 // indirect
	github.com/tophergopher/dbtest v0.3.0 // indirect
	github.com/xdg-go/scram v1.4.0 // indirect
	github.com/xdg-go/stringprep v1.0.4 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

// The library comes from the working tree, so a change to it is tested here
// before it is tagged.
replace github.com/tophergopher/genericmongo => ..

replace github.com/tophergopher/genericmongo/driverv2 => ../driverv2
