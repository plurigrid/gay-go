module gay-go

go 1.21

require (
	dafny v0.0.0
	System_ v0.0.0
	ConcreteGalois v0.0.0
)

// For cmd/verified integration with Dafny-compiled Galois module
replace dafny => ../galois_handoff-go/src/dafny
replace System_ => ../galois_handoff-go/src/System_
replace ConcreteGalois => ../galois_handoff-go/src/ConcreteGalois
