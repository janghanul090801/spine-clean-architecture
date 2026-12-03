package mocks

import "github.com/janghanul090801/spine-clean-architecture/domain"

// Mockery가 생성한 mock이 현재 domain 인터페이스와 일치하는지 컴파일 시점에 확인합니다.
var (
	_ domain.AuthUseCase    = (*AuthUseCase)(nil)
	_ domain.ProfileUseCase = (*ProfileUseCase)(nil)
	_ domain.TaskUseCase    = (*TaskUseCase)(nil)
	_ domain.TaskRepository = (*TaskRepository)(nil)
	_ domain.UserRepository = (*UserRepository)(nil)
)
