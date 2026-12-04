package service

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/require"
)

type mockRepo struct{mock.Mock}
func(m *mockRepo)ByEmail(email string)(User,error){
    args:=m.Called(email)
    return args.Get(0).(User),args.Error(1)
}
var _ UserRepo=(*mockRepo)(nil)

func TestService_WithMock(t *testing.T){
    m:=new(mockRepo)
    t.Cleanup(func(){m.AssertExpectations(t)})
    m.On("ByEmail","test@example.com").Return(User{ID:7,Email:"test@example.com"},nil).Once()
    svc:=New(m)
    id,err:=svc.FindIDByEmail("test@example.com")
    require.NoError(t,err)
    assert.Equal(t,int64(7),id)
}
