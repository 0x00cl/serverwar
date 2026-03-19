// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"testing"

	"serverwar/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func TestValidateStruct_ValidRegisterPlayerRequest(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.RegisterPlayerRequest{
		Username: "hacker123",
	}

	err := v.Validate(&req)
	assert.Nil(t, err, "Expected no validation errors for valid request")
}

func TestValidateStruct_InvalidUsername_TooShort(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.RegisterPlayerRequest{
		Username: "ab",
	}

	err := v.Validate(&req)
	assert.NotNil(t, err, "Expected validation error for username too short")
	errs := err.(validator.ValidationErrors)
	assert.Len(t, errs, 1)
	assert.Equal(t, "Username", errs[0].Field())
}

func TestValidateStruct_InvalidUsername_TooLong(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.RegisterPlayerRequest{
		Username: "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz",
	}

	err := v.Validate(&req)
	assert.NotNil(t, err, "Expected validation error for username too long")
}

func TestValidateStruct_InvalidUsername_NotAlphanum(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.RegisterPlayerRequest{
		Username: "hacker!",
	}

	err := v.Validate(&req)
	assert.NotNil(t, err, "Expected validation error for username not alphanumeric")
}

func TestValidateStruct_EmptyUsername(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.RegisterPlayerRequest{
		Username: "",
	}

	err := v.Validate(&req)
	assert.NotNil(t, err, "Expected validation error for empty username")
}

func TestValidateStruct_ValidAttackRequest(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.AttackRequest{
		AttackingIP: "192.168.1.1",
	}

	err := v.Validate(&req)
	assert.Nil(t, err, "Expected no validation errors for valid attack request")
}



func TestValidateStruct_InvalidAttackingIP(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.AttackRequest{
		AttackingIP: "999.999.999.999",
	}

	err := v.Validate(&req)
	assert.NotNil(t, err, "Expected validation error for invalid attacking IP")
}

func TestValidateStruct_EmptyAttackRequest(t *testing.T) {
	v := &StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())}
	req := service.AttackRequest{
		AttackingIP: "",
	}

	err := v.Validate(&req)
	assert.NotNil(t, err, "Expected validation error for empty attack request")
	errs := err.(validator.ValidationErrors)
	assert.Len(t, errs, 1, "Expected 1 validation error")
}


