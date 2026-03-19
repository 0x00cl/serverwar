// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"github.com/go-playground/validator/v10"
)

type StructValidator struct {
	ValidateInst *validator.Validate
}

func (v *StructValidator) Validate(out any) error {
	return v.ValidateInst.Struct(out)
}
