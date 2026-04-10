package outbound

import "github.com/benmunyasya/taskmanager/internal/users/model"

// Repository defines the contract for user persistence.
type Repository interface {
    Save(user model.User) (model.User, error)
    FindByUsername(username string) (model.User, error)
    FindByID(id int) (model.User, error)
}
