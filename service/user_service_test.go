package service

import (
	"fmt"
	"testing"

	"practice-8/repository"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestGetUserByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "test"}
	mockRepo.EXPECT().GetUserByID(1).Return(user, nil)

	result, err := svc.GetUserByID(1)
	assert.NoError(t, err)
	assert.Equal(t, user, result)
}

func TestCreateUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "test", Email: "test@example.com"}
	mockRepo.EXPECT().CreateUser(user).Return(nil)

	err := svc.CreateUser(user)
	assert.NoError(t, err)
}

func TestRegisterUser(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(m *repository.MockUserRepository, user *repository.User, email string)
		wantErr   bool
		errSubstr string
	}{
		{
			name: "user already exists",
			setupMock: func(m *repository.MockUserRepository, user *repository.User, email string) {
				m.EXPECT().GetByEmail(email).Return(&repository.User{}, nil)
			},
			wantErr:   true,
			errSubstr: "already exists",
		},
		{
			name: "new user success",
			setupMock: func(m *repository.MockUserRepository, user *repository.User, email string) {
				m.EXPECT().GetByEmail(email).Return(nil, nil)
				m.EXPECT().CreateUser(user).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repo error on GetByEmail",
			setupMock: func(m *repository.MockUserRepository, user *repository.User, email string) {
				m.EXPECT().GetByEmail(email).Return(nil, fmt.Errorf("db error"))
			},
			wantErr:   true,
			errSubstr: "error getting",
		},
		{
			name: "CreateUser fails",
			setupMock: func(m *repository.MockUserRepository, user *repository.User, email string) {
				m.EXPECT().GetByEmail(email).Return(nil, nil)
				m.EXPECT().CreateUser(user).Return(fmt.Errorf("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository.NewMockUserRepository(ctrl)
			svc := NewUserService(mockRepo)

			user := &repository.User{ID: 2, Name: "new", Email: "new@example.com"}
			email := user.Email
			tt.setupMock(mockRepo, user, email)

			err := svc.RegisterUser(user, email)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errSubstr != "" {
					assert.Contains(t, err.Error(), tt.errSubstr)
				}
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestUpdateUserName(t *testing.T) {
	tests := []struct {
		name      string
		id        int
		newName   string
		setupMock func(m *repository.MockUserRepository)
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "empty name",
			id:        2,
			newName:   "",
			wantErr:   true,
			errSubstr: "name cannot be empty",
		},
		{
			name:    "user not found",
			id:      2,
			newName: "new",
			setupMock: func(m *repository.MockUserRepository) {
				m.EXPECT().GetUserByID(2).Return(nil, fmt.Errorf("not found"))
			},
			wantErr: true,
		},
		{
			name:    "successful update",
			id:      2,
			newName: "new",
			setupMock: func(m *repository.MockUserRepository) {
				user := &repository.User{ID: 2, Name: "old"}
				m.EXPECT().GetUserByID(2).Return(user, nil)
				m.EXPECT().UpdateUser(gomock.Any()).DoAndReturn(func(u *repository.User) error {
					if u.Name != "new" {
						return fmt.Errorf("name not updated")
					}
					return nil
				})
			},
			wantErr: false,
		},
		{
			name:    "UpdateUser fails",
			id:      2,
			newName: "new",
			setupMock: func(m *repository.MockUserRepository) {
				user := &repository.User{ID: 2, Name: "old"}
				m.EXPECT().GetUserByID(2).Return(user, nil)
				m.EXPECT().UpdateUser(gomock.Any()).Return(fmt.Errorf("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository.NewMockUserRepository(ctrl)
			svc := NewUserService(mockRepo)

			if tt.setupMock != nil {
				tt.setupMock(mockRepo)
			}

			err := svc.UpdateUserName(tt.id, tt.newName)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errSubstr != "" {
					assert.Contains(t, err.Error(), tt.errSubstr)
				}
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestDeleteUser(t *testing.T) {
	tests := []struct {
		name      string
		id        int
		setupMock func(m *repository.MockUserRepository)
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "attempt to delete admin",
			id:        1,
			wantErr:   true,
			errSubstr: "not allowed",
		},
		{
			name: "successful delete",
			id:   2,
			setupMock: func(m *repository.MockUserRepository) {
				m.EXPECT().DeleteUser(2).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repository error",
			id:   2,
			setupMock: func(m *repository.MockUserRepository) {
				m.EXPECT().DeleteUser(2).Return(fmt.Errorf("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := repository.NewMockUserRepository(ctrl)
			svc := NewUserService(mockRepo)

			if tt.setupMock != nil {
				tt.setupMock(mockRepo)
			}

			err := svc.DeleteUser(tt.id)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errSubstr != "" {
					assert.Contains(t, err.Error(), tt.errSubstr)
				}
				return
			}
			assert.NoError(t, err)
		})
	}
}
