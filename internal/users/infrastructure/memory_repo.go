package infrastructure

import (
    "errors"
    "github.com/benmunyasya/taskmanager/internal/users/model"
    "github.com/benmunyasya/taskmanager/internal/users/outbound"
)

type MemoryUserRepo struct {
    users  []model.User
    nextID int
}

func NewMemoryUserRepo() outbound.Repository {
    return &MemoryUserRepo{users: []model.User{}, nextID: 1}
}

func (r *MemoryUserRepo) Save(user model.User) (model.User, error) {
    user.ID = r.nextID
    r.nextID++
    r.users = append(r.users, user)
    return user, nil
}

func (r *MemoryUserRepo) FindByUsername(username string) (model.User, error) {
    for _, u := range r.users {
        if u.Username == username {
            return u, nil
        }
    }
    return model.User{}, errors.New("user not found")
}

func (r *MemoryUserRepo) FindByID(id int) (model.User, error) {
    for _, u := range r.users {
        if u.ID == id {
            return u, nil
        }
    }
    return model.User{}, errors.New("user not found")
}
