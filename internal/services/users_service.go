package services

import (
	"context"
	"errors"

	"github.com.br/luisfpaula/prj-crud-usuarios-db/internal/store/pgstore"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	pool    *pgxpool.Pool
	queries *pgstore.Queries
}

var ErrUserNotFound = errors.New("user not found")

func NewUserService(pool *pgxpool.Pool) UserService {
	return UserService{
		pool:    pool,
		queries: pgstore.New(pool),
	}
}

func (us *UserService) CreateUser(ctx context.Context, firstName, lastName, bio string) (uuid.UUID, error) {

	args := pgstore.CreateUserParams{
		FirstName: firstName,
		LastName:  lastName,
		Biography: bio,
	}

	id, err := us.queries.CreateUser(ctx, args)

	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (us *UserService) GetAllUsers(ctx context.Context) ([]pgstore.User, error) {

	users, err := us.queries.GetAllUsers(ctx)

	if err != nil {
		return []pgstore.User{}, err
	}

	return users, nil
}

func (us *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (pgstore.User, error) {

	user, err := us.queries.GetUserById(ctx, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgstore.User{}, ErrUserNotFound
		}
		return pgstore.User{}, err
	}

	return user, nil
}

func (us *UserService) DeleteUserByID(ctx context.Context, id uuid.UUID) error {

	err := us.queries.DeleteUser(ctx, id)

	if err != nil {
		return err
	}

	return nil
}
