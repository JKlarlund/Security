package main

import (
	"math/big"
)

func calculatePublicKey(base *big.Int, privateKey *big.Int, prime *big.Int) *big.Int {
	return new(big.Int).Exp(base, privateKey, prime)
}

func calculateRS(PI *PublicInformation, privateKey *big.Int, msg *big.Int) (*big.Int, *big.Int) {
	return calculateR(PI, privateKey), calculateS(PI, privateKey, msg)
}

func calculateR(PI *PublicInformation, privateKey *big.Int) *big.Int {
	return new(big.Int).Exp(PI.Base, privateKey, PI.Prime)
}

func calculateS(PI *PublicInformation, privateKey *big.Int, msg *big.Int) *big.Int {
	return new(big.Int).Mod(
		new(big.Int).Mul(
			new(big.Int).Exp(
				PI.Pk, privateKey, PI.Prime,
			),
			msg,
		),
		PI.Prime,
	)
}

func decryptRS(PI *PublicInformation, privateKey *big.Int, R *big.Int, S *big.Int) *big.Int {
	return new(big.Int).Mod(
		new(big.Int).Mul(decryptR(PI, privateKey, R), S),
		PI.Prime,
	)
}

func decryptR(PI *PublicInformation, privateKey *big.Int, R *big.Int) *big.Int {
	rInverse := new(big.Int).ModInverse(R, PI.Prime)
	return new(big.Int).Exp(rInverse, privateKey, PI.Prime)

}
