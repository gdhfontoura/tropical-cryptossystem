# Tropical Cryptography

An academic Go prototype exploring cryptographic constructions based on tropical geometry. It includes an experimental Diffie–Hellman-style key exchange, ElGamal-style public-key encryption, and a symmetric block cipher called TropiFeistel.

The asymmetric constructions take inspiration from Learning With Errors (LWE) and use cyclic min-plus convolution. TropiFeistel uses a Feistel network with a round function based on tropical convolution.

## Repository layout

| Path | Contents |
| --- | --- |
| `exec/` | Demo and timing measurements for all three constructions |
| `pkg/algebra/` | Convolution, parameters, and benchmarks |
| `pkg/crypto/` | Key exchange, public-key encryption, TropiFeistel, tests, and benchmarks |
| `pkg/utils/` | Seed generation and expansion, and centered binomial sampling |

## Where to find each part of the report

| Topic | Implementation | Report section |
| --- | --- | --- |
| Tropical semiring | [tropical.go](pkg/algebra/tropical.go) | 1.2 |
| Cyclic convolution | [tropical.go](pkg/algebra/tropical.go) | 2.2 |
| AES-CTR seed expansion | [noise.go](pkg/utils/noise.go) | 3.2 |
| LWE-inspired noise | [noise.go](pkg/utils/noise.go) | 4.1 |
| Diffie–Hellman-style key exchange and reconciliation | [dh.go](pkg/crypto/dh.go) | 5 and 5.3 |
| ElGamal-style public-key encryption | [elgamal.go](pkg/crypto/elgamal.go) | 6 |
| TropiFeistel block cipher | [tropifeistel.go](pkg/crypto/tropifeistel.go) | 8–10 |
| Empirical checks | [tropifeistel_test.go](pkg/crypto/tropifeistel_test.go) | 11 |

## Parameters

`TropicalGroup` holds the vector length (`N`), coefficient modulus (`Q`), and centered binomial noise bound (`Beta`). The demo uses `N = 512`, `Q = 256`, and `Beta = 12`. The reconciliation thresholds are specific to `Q = 256`.

The demo uses the 32-byte output of the key exchange as the TropiFeistel key. TropiFeistel processes 32-byte blocks in 16 rounds.

## Run locally

Requires Go 1.21 or later.

Run the demonstration from the repository root:

```sh
go run ./exec
```

Run the functional tests and empirical checks:

```sh
go test -v ./...
```

Run the benchmarks and report memory allocations:

```sh
go test -bench '.' -benchmem -count=1 ./pkg/algebra ./pkg/crypto
```

The tests cover round trips and selected avalanche and translation measurements. These measurements describe the tested cases. The project is intended for study and experimentation.
