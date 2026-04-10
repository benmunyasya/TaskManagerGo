package infrastructure

import (
    "context"
    "errors"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/benmunyasya/taskmanager/internal/users/model"
    "github.com/benmunyasya/taskmanager/internal/users/outbound"
)

type PostgresUserRepo struct {
    db *pgxpool.Pool
}

func NewPostgresUserRepo(db *pgxpool.Pool) outbound.Repository {
    return &PostgresUserRepo{db: db}
}

func (r *PostgresUserRepo) Save(user model.User) (model.User, error) {
    query := `
        INSERT INTO users (username, password_hash)
        VALUES ($1, $2)
        RETURNING id;
    `
    err := r.db.QueryRow(context.Background(), query,
        user.Username, user.Password_hash).
        Scan(&user.ID)

    if err != nil {
        return model.User{}, err
    }
    return user, nil
}

func (r *PostgresUserRepo) FindByUsername(username string) (model.User, error) {
    query := `
        SELECT id, username, password_hash
        FROM users WHERE username = $1;
    `
    var u model.User
    err := r.db.QueryRow(context.Background(), query, username).
        Scan(&u.ID, &u.Username, &u.Password_hash)

    if err != nil {
        return model.User{}, errors.New("user not found")
    }
    return u, nil
}

func (r *PostgresUserRepo) FindByID(id int) (model.User, error) {
    query := `
        SELECT id, username, password_hash
        FROM users WHERE id = $1;
    `
    var u model.User
    err := r.db.QueryRow(context.Background(), query, id).
        Scan(&u.ID, &u.Username, &u.Password_hash)

    if err != nil {
        return model.User{}, errors.New("user not found")
    }
    return u, nil
}
