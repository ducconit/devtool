package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"devtool/internal/domain"
	"devtool/internal/service"
	mocks "devtool/mocks/service"
)

func TestAgentService_CreateAgent_WithMock(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockAgentRepository(t)
	svc := service.NewAgentService(mockRepo)

	input := domain.Agent{
		Name:    "Autonomous Coding Agent",
		Type:    "antigravity",
		Command: "agy",
		WorkDir: "/workspace",
	}

	expectedResult := &domain.Agent{
		ID:      "ag_123456",
		Name:    input.Name,
		Type:    input.Type,
		Command: input.Command,
		WorkDir: input.WorkDir,
		Status:  "stopped",
		EnvVars: "{}",
	}

	// Mock expectation: CreateAgent called with any generated ID and defaults
	mockRepo.On("CreateAgent", ctx, mock.MatchedBy(func(a domain.Agent) bool {
		return a.Name == input.Name && a.Type == input.Type && a.Status == "stopped"
	})).Return(expectedResult, nil).Once()

	res, err := svc.CreateAgent(ctx, input)
	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "ag_123456", res.ID)
	assert.Equal(t, "stopped", res.Status)
}

func TestAgentService_GetAgent_NotFound_WithMock(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockAgentRepository(t)
	svc := service.NewAgentService(mockRepo)

	expectedErr := errors.New("agent not found in database")
	mockRepo.EXPECT().GetAgentByID(ctx, "non_existent_id").Return(nil, expectedErr).Once()

	res, err := svc.GetAgent(ctx, "non_existent_id")
	assert.Error(t, err)
	assert.Nil(t, res)
	assert.Equal(t, expectedErr, err)
}

func TestDevOpsService_ToggleService_WithMock(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockDevOpsRepository(t)
	svc := service.NewDevOpsService(mockRepo)

	// Case 1: Service is stopped -> toggle should update status to "active"
	svcItem := &domain.ServiceItem{
		ID:     "svc_postgres",
		Name:   "PostgreSQL 18",
		Status: "stopped",
	}

	mockRepo.EXPECT().GetServiceByID(ctx, "svc_postgres").Return(svcItem, nil).Once()
	mockRepo.EXPECT().UpdateServiceStatus(ctx, "svc_postgres", "active").Return(nil).Once()

	err := svc.ToggleService(ctx, "svc_postgres")
	assert.NoError(t, err)
}
