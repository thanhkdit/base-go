### Khởi tạo dự án với docker:
  ```bash
      make start
  ```

Chú ý: Truy cập vào docker container:
### Migrate:
1. Tạo bảng migrations:
- `go run main.go init migration`
2. Up/Down function
- Up: `go run main.go migrate up`
- Down: `go run main.go migrate down [number]`
3. Tạo migration
- `go run main.go make:migration [module_name] [file_name]`
- `ex: go run main.go make:migration user create_user_table`

### Cập nhật dependency
- Chạy lệnh này mỗi khi thay đổi dependency của 1 struct
- Lệnh:
  + `wire gen ./...`

### Thêm 1 module mới:
- Tạo 1 thư mục mới với cấu trúc tương tự app/modules/user
- Đăng ký dependency cho controller, service, repository.
  + Trong module mới tạo: app/modules/new_module/wire.go
  + Ví dụ:
      ```bash
          func InitUserController() *controllers.UserController {
              wire.Build(
                  database.GetDB, // DB connection
                  userRepository.NewUserRepository,             // UserRepository
                  services.NewUserService,                      // UserService
                  controllers.NewUserController,                // UserController
              )
              return &controllers.UserController{}
          }
      ```
- Cập nhật file thực thi wire:
  + `wire gen ./...`
- Vào infra/route.go để đăng ký route cho module mới
  + Ví dụ:
      ```bash
          userController := users.InitUserController()
          userRoute.RegisterRoutes(api, userController)
      ```
- Vào infra/migrations/registration.go => thêm migration của module vừa thêm vào mảng
- End.
