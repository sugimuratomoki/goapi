package main

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"ichiyoshi.co.jp/api/internal/handler"
	"ichiyoshi.co.jp/api/internal/repository"
	"ichiyoshi.co.jp/api/internal/routes"
	"ichiyoshi.co.jp/api/internal/service"
)


func main() {
  injector := do.New()

  /* リポジトリの登録 */
	do.Provide(injector, func(i do.Injector) (*repository.UserRepository, error) {
    return repository.NewUserRepository()
  })

	/* サービスの登録 */
	do.Provide(injector, func(i do.Injector) (*service.UserService, error) {
    r := do.MustInvoke[*repository.UserRepository](i)
    return service.NewUserService(r)
  })

	/* ハンドラの登録 */
	do.Provide(injector, func(i do.Injector) (*handler.UserHandler, error) {
    s := do.MustInvoke[*service.UserService](i)
    return handler.NewUserHandler(s)
  })

	/* Echoルーターの登録 */
	do.Provide(injector, func(i do.Injector) (*echo.Echo, error) {
    h := do.MustInvoke[*handler.UserHandler](i)
    return routes.SetupRouter(h)
  })

	/* ルーターを呼び出し */
	e := do.MustInvoke[*echo.Echo](injector)

	/* サーバー起動 */
	e.Logger.Fatal(e.Start(":8081"))
}