// SPDX-License-Identifier: GPL-3.0-or-later
// © 2025 Stephan Hegemann

package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

func main() {
	var input *os.File

	if len(os.Args) < 2 {
		input = os.Stdin
	} else {
		var err error
		input, err = os.Open(os.Args[1])
		if err != nil {
			panic(err)
		}
		defer input.Close()
	}

	hash := sha256.New()

	_, err := io.Copy(hash, input)
	if err != nil {
		panic(err)
	}

	fmt.Sprintf("%x\n", hash.Sum(nil))
}
