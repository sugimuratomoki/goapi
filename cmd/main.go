package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/samber/do/v2"
	"ichiyoshi.co.jp/api/internal/handler"
	"ichiyoshi.co.jp/api/internal/repository"
	"ichiyoshi.co.jp/api/internal/service"
	"ichiyoshi.co.jp/api/routes"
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

	/* Ginルーターの登録 */
	do.Provide(injector, func(i do.Injector) (*gin.Engine, error) {
    h := do.MustInvoke[*handler.UserHandler](i)
    return routes.SetupRouter(h)
  })

	/* ルーターを呼び出し */
	router := do.MustInvoke[*gin.Engine](injector)

	/* サーバー起動 */
	if err := router.Run(":8081"); err != nil {
		log.Fatal(err)
	}
}