package main

import "github.com/google/uuid"

type contextKey string

const userContextKey = contextKey("user")

type UserClaims struct {
	UserID uuid.UUID
	Email  string
	Name   string
}
