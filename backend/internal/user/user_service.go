package user

import (
	"backend/util"
	"context"
	"database/sql"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	secretKey = "secret-dfsdfdsfjsdoifjsdoifjsecret-dfsdfdsfjsdoifjsdoifjsecret-dfsdfdsfjsdoifjsdoifjsecret-dfsdfdsfjsdoifjsdoifjsecret-dfsdfdsfjsdoifjsdoifj"
)

type service struct {
	Repository
	timeout time.Duration
}

type MyJwClaims struct {
	ID       string `json:"id"`
	UserName string `json:"username"`
	jwt.RegisteredClaims
}

func (s service) Login(c context.Context, req *LoginUserReq) (*LoginUserRes, error) {
	ctx, cancel := context.WithTimeout(c, s.timeout)
	defer cancel()

	u, err := s.Repository.GetUserByEmail(ctx, req.Email)

	if err != nil {
		if err == sql.ErrNoRows {
			return &LoginUserRes{}, errors.New("user not found")
		}
		return &LoginUserRes{}, err
	}

	if err = util.CheckPassword(req.Password, u.Password); err != nil {
		log.Printf("CheckPassword error: %v\n", err)
		return &LoginUserRes{}, errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, MyJwClaims{
		ID:       strconv.Itoa(int(u.ID)),
		UserName: u.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    strconv.Itoa(int(u.ID)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	})

	signedString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return nil, err
	}

	return &LoginUserRes{
		Username:    u.Username,
		ID:          strconv.Itoa(int(u.ID)),
		accessToken: signedString,
	}, nil
}

func NewService(repository Repository) Service {
	return &service{
		repository,
		time.Duration(2) * time.Second,
	}
}

func (s service) CreateUser(c context.Context, req *CreateUserReq) (*CreateUserRes, error) {
	ctx, cancel := context.WithTimeout(c, s.timeout)
	defer cancel()

	hashedPassword, err := util.HashPassword(req.Password)

	if err != nil {
		return nil, err
	}

	u := &User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
	}

	r, err := s.Repository.CreateUser(ctx, u)
	if err != nil {
		return nil, err
	}

	res := &CreateUserRes{
		ID:       strconv.Itoa(int(r.ID)),
		Username: r.Username,
		Email:    r.Email,
	}
	return res, nil
}
