module github.com/temarilink/core

go 1.22

require (
	github.com/go-chi/chi/v5 v5.1.0
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/lib/pq v1.10.9
	golang.org/x/crypto v0.0.0-00010101000000-000000000000
)

replace golang.org/x/crypto => github.com/golang/crypto v0.31.0
