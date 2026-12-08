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
	"buggeon/internal/db"
	"buggeon/internal/dto"
	"buggeon/internal/repositories"
	s3storage "buggeon/internal/s3Storage"
	"buggeon/internal/security"
	"context"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

var (
	userRepo    *repositories.UserRepo
	s3Storage   *s3storage.S3Storage
	userCache   *cache.UserCache
	userService *UserService
)

func TestMain(m *testing.M) {

	godotenv.Load("../../.env")

	mongoHost := os.Getenv("DB_HOST")
	mongoPort := os.Getenv("DB_PORT")
	mongoUser := os.Getenv("DB_USER")
	mongoPassword := os.Getenv("DB_PASSWORD")

	fmt.Printf("mongodb://%s:%s@%s:%s/?authSource=admin", mongoUser, mongoPassword, mongoHost, mongoPort)

	if err := db.Connect(mongoHost, mongoPort, mongoUser, mongoPassword); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	userRepo = repositories.NewUserRepoWithTestDb()
	s3Storage = s3storage.NewS3Storage()
	userCache = cache.NewUserCache(500)
	userService = NewUserService(userRepo, tokenService, s3Storage, userCache)

	code := m.Run()

	os.Exit(code)

}

func TestUserService_RegisterUser_Success(t *testing.T) {

	user, err := userService.Register(context.Background(), &dto.UserRegistrationDto{
		Name:     "test_user",
		Login:    "@test_user",
		Email:    "test_user@gmail.com",
		Password: "testuser1234",
	})

	if err != nil {
		t.Errorf("Error while registing user: %v", err)
	}

	res, err := userRepo.GetByLogin(context.Background(), "@test_user")

	if err != nil {
		t.Errorf("Error while fetch user by test login: %v", err)
	}

	if res.ID != user.ID {
		t.Errorf("User IDs from db and from service answer are not matching")
	}

	if res.Name != user.Name {
		t.Errorf("User names from db and from service answer are not matching")
	}

	if res.Login != user.Login {
		t.Errorf("User logins from db and from service answer are not matching")
	}

	status, err := security.VerifyPassword("testuser1234", res.Password)

	if err != nil {
		t.Errorf("Failed to validate passwords from db and from service answer: %v", err)
	}

	if !status {
		t.Errorf("User passwords from db and from service answer are not matching")
	}

}

func TestUserService_LoginUser_Success(t *testing.T) {

	_, err := userService.Login(context.Background(), &dto.UserLoginDto{
		Login:    "@test_user",
		Password: "@testuser1234",
	})

	if err != nil {
		t.Errorf("Failed to login with provided credentials: %v", err)
	}

	//...

}
