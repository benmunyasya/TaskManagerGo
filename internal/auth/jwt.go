package auth

import (
    "os"
    "time"
    "github.com/golang-jwt/jwt/v5"
)

func getSecret() []byte {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        panic("JWT_SECRET not set in environment")
    }
    return []byte(secret)
}

type Claims struct {
    UserID   int    `json:"user_id"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}

func GenerateToken(userID int, username string) (string, error) {
    expiration := time.Now().Add(24 * time.Hour)
    claims := &Claims{
        UserID:   userID,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(expiration),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(getSecret())
}

func ValidateToken(tokenStr string) (*Claims, error) {
    claims := &Claims{}
    token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
        return getSecret(), nil
    })
    if err != nil || !token.Valid {
        return nil, err
    }
    return claims, nil
}

func ExtractClaims(tokenStr string) (*Claims, error) {
    return ValidateToken(tokenStr)
}
