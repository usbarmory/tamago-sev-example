// Copyright (c) The tamago-sev-example authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package kvm

import (
	"crypto/hkdf"
	"crypto/sha256"
	"fmt"
	"runtime/goos"

	"golang.org/x/crypto/ssh"

	"github.com/usbarmory/tamago/kvm/sev"
)

const retries = 8

func deriveGuestKey() (key []byte, err error) {
	if GHCB == nil {
		return nil, fmt.Errorf("GHCB not present")
	}

	// Perform key derivation from the physical CPU keys, bound to the
	// Guest Policy and VM identity.
	req := &sev.KeyRequest{
		KeySelect:        sev.RootKeySelVCEK,
		GuestFieldSelect: sev.GuestSVN | sev.Measurement | sev.GuestPolicy,
	}

	vmpck := Secrets.VMPCK0[:]

	// retry a few times as this might faile due to vCPU switch
	for _ = range retries {
		ghcb := GHCB[goos.ProcID()]

		if key, err = ghcb.DeriveKey(req, vmpck, 0); err != nil {
			continue
		}

		break
	}

	return
}

// Signer derives a signer uniquely and deterministically generated for this VM
// for attestation purposes.
func Signer() (deviceKey ssh.Signer, err error) {
	var key []byte

	if key, err = deriveGuestKey(); err != nil {
		return nil, fmt.Errorf("could not derive key, %v", err)
	}

	algo := ssh.KeyAlgoMLDSA44Ed25519

	if key, err = hkdf.Key(sha256.New, key, nil, algo, sha256.BlockSize); err != nil {
		return nil, fmt.Errorf("could not perform hkdf, %v", err)
	}

	pk, err := ssh.NewCompositePrivateKey(ssh.KeyAlgoMLDSA44Ed25519, key)

	if err != nil {
		return nil, fmt.Errorf("could not perform keygen, %v", err)
	}

	return ssh.NewSignerFromKey(pk)
}
