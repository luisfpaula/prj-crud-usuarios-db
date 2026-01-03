package user

import (
	"context"

	"github.com.br/luisfpaula/prj-crud-usuarios-db/internal/validator"
)

type CreateUserReq struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

func (req CreateUserReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.NotBlank(req.FirstName), "first_name", "this field cannot be empty")
	eval.CheckField(validator.NotBlank(req.LastName), "last_name", "this field cannot be empty")
	eval.CheckField(validator.NotBlank(req.Biography), "biography", "this field cannot be empty")
	eval.CheckField(
		validator.MinChars(req.Biography, 10) &&
			validator.MaxChars(req.Biography, 255), "bio", "this filed must have a lenght between 10 and 255")

	return eval
}
