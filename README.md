# Financial Transaction Validator

White box testing otomatis untuk sistem klasifikasi transaksi keuangan menggunakan Golang.

## Fitur
- Validasi input (amount, tier, login attempts)
- Klasifikasi risiko berdasarkan konteks (weekend/weekday, tier)
- Full path coverage (100% statement coverage)

## Jalankan Testing
```bash
go test -v
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
