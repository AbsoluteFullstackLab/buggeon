// Buggeon - SelfHosted service for bug and task tracking
// Copyright (C) 2026 DEVE corp.

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.

// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package services

import (
	"buggeon/internal/cache"
	"buggeon/internal/dto"
	"buggeon/internal/models"
	"buggeon/internal/repositories"
	s3storage "buggeon/internal/s3Storage"
	"buggeon/internal/security"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"mime/multipart"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserService struct {
	userRepo     *repositories.UserRepo
	tokenService *TokenService
	s3Storage    *s3storage.S3Storage
	cache        *cache.UserCache
}

func NewUserService(
	userRepo *repositories.UserRepo,
	tokenService *TokenService,
	s3Storage *s3storage.S3Storage,
	cache *cache.UserCache,
) *UserService {
	return &UserService{
		userRepo:     userRepo,
		tokenService: tokenService,
		s3Storage:    s3Storage,
		cache:        cache,
	}
}

func (s *UserService) Register(ctx context.Context, loginDto *dto.UserRegistrationDto) (dto.UserAuthResponseDto, error) {

	passwordHash, err := security.HashPassword(loginDto.Password)

	if err != nil {
		return dto.UserAuthResponseDto{}, err
	}

	userID := primitive.NewObjectID()

	initialAvatar, err := randomHexColor()

	fmt.Println("Initial avatar: " + initialAvatar)

	if err != nil {
		initialAvatar = "#FF0000"
	}

	user := &models.User{
		ID:        userID,
		Name:      loginDto.Name,
		Email:     loginDto.Email,
		AvatarKey: initialAvatar,
		Login:     loginDto.Login,
		Password:  passwordHash,
		Role:      "user",
	}

	tokenPair, err := s.tokenService.GenerateTokensPair(userID.Hex())

	if err != nil {
		return dto.UserAuthResponseDto{}, err
	}

	user.RefreshTokens = []string{tokenPair.RefreshToken}

	s.userRepo.CreateUser(ctx, user)

	return dto.UserAuthResponseDto{
		ID:        user.ID,
		Tokens:    tokenPair,
		Name:      user.Name,
		Login:     user.Login,
		Email:     user.Email,
		AvatarKey: user.AvatarKey,
	}, nil

}

func (s *UserService) Login(ctx context.Context, loginDto *dto.UserLoginDto) (dto.UserAuthResponseDto, error) {

	user, err := s.userRepo.GetByLogin(ctx, loginDto.Login)

	if err != nil {
		return dto.UserAuthResponseDto{}, err
	}

	verificationResult, _ := security.VerifyPassword(loginDto.Password, user.Password)

	if verificationResult == true {

		tokensPair, err := s.tokenService.GenerateTokensPair(user.ID.Hex())

		if err != nil {
			return dto.UserAuthResponseDto{}, err
		}

		return dto.UserAuthResponseDto{
			ID:        user.ID,
			Tokens:    tokensPair,
			Name:      user.Name,
			Login:     user.Login,
			Email:     user.Email,
			AvatarKey: user.AvatarKey,
		}, s.userRepo.AddRefreshToken(ctx, user.ID, tokensPair.RefreshToken)

	}

	return dto.UserAuthResponseDto{}, errors.New("Unathorized")

}

func (s *UserService) UpdateUser(ctx context.Context, userID string, newUserData *models.User) (*models.User, error) {

	userObjID, err := primitive.ObjectIDFromHex(userID)

	if err != nil {
		return &models.User{}, err
	}

	return newUserData, s.userRepo.UpdateUser(ctx, userObjID, newUserData)

}

func (s *UserService) RefreshAccessToken(ctx context.Context, refreshToken string) (models.TokenResponse, error) {

	user, err := s.userRepo.GetByRefreshToken(ctx, refreshToken)

	if err != nil {
		return models.TokenResponse{}, err
	}

	tokenPair, err := s.tokenService.RefreshAccessToken(refreshToken)

	if err != nil {
		return models.TokenResponse{}, err
	}

	return tokenPair, s.userRepo.UpdateRefreshToken(ctx, user.ID, refreshToken, tokenPair.RefreshToken)

}

func (s *UserService) GetUser(ctx context.Context, userID string) (models.User, error) {

	return s.userRepo.GetUser(ctx, userID)

}

func (s *UserService) GetUsers(ctx context.Context) ([]models.User, error) {

	return s.userRepo.GetUsers(ctx)

}

func (s *UserService) SetAvatar(ctx context.Context, userID string, avatar *multipart.FileHeader) (string, error) {

	src, err := avatar.Open()

	if err != nil {
		return "", err
	}

	key := fmt.Sprintf("users/%s/avatar/%s", userID, avatar.Filename)

	err = s.s3Storage.Upload(context.TODO(), key, src, avatar.Header.Get("Content-Type"))

	if err != nil {
		return "", err
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("buggeon/%s", key), s.userRepo.SetAvatar(ctx, userObjID, fmt.Sprintf("buggeon/%s", key))

}

func randomHexColor() (string, error) {

	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return "#" + hex.EncodeToString(b), nil

}
