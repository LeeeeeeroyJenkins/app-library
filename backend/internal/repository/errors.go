package repository

import "errors"

var ErrNotFound = errors.New("not found")

type ErrBookActiveLoans struct{}

func (ErrBookActiveLoans) Error() string { return "book has active loans" }

type ErrNoCopies struct{}

func (ErrNoCopies) Error() string { return "no copies available" }

type ErrForbidden struct{}

func (ErrForbidden) Error() string { return "forbidden" }

type ErrAlreadyReturned struct{}

func (ErrAlreadyReturned) Error() string { return "already returned" }

type ErrDuplicateEmail struct{}

func (ErrDuplicateEmail) Error() string { return "email already registered" }
