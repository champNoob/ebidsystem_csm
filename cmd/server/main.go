package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ebidsystem_csm/internal/api/handler"
	"ebidsystem_csm/internal/api/route"
	"ebidsystem_csm/internal/config"
	"ebidsystem_csm/internal/matching"
	db "ebidsystem_csm/internal/pkg/database"
	"ebidsystem_csm/internal/pkg/security"
	"ebidsystem_csm/internal/repository/mysql"
	"ebidsystem_csm/internal/service"
)

func main() {
	if err := security.ConfigureJWT(os.Getenv("JWT_SECRET")); err != nil {
		log.Fatal(err)
	}

	// 1. 加载配置：
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	// 2. 初始化数据库：
	if err := db.InitMySQL(cfg.MySQL); err != nil {
		log.Fatalf("init mysql failed: %v", err)
	}
	if err := db.InitRedis(cfg.Redis); err != nil {
		log.Fatalf("init redis failed: %v", err)
	}

	// 3. 初始化撮合引擎（matching）
	engine := matching.NewEngine()
	engine.Start()

	// 4. 初始化仓储层（repository）
	userRepo := mysql.NewUserRepo(db.MySQL)
	adminRepo := mysql.NewAdminRepo(db.MySQL)
	orderRepo := mysql.NewOrderRepo(db.MySQL)

	// 5. 初始化服务层（service）
	orderService := service.NewOrderService(orderRepo, engine)
	userService := service.NewUserService(userRepo)
	adminService := service.NewAdminService(adminRepo)
	orderService.StartMatchEventListener()                                         //先启动撮合事件监听器
	if err := orderService.RecoverActiveOrders(context.Background()); err != nil { //再恢复活跃订单
		log.Fatalf("recover active orders failed: %v", err)
	}

	// 6. 初始化处理器（Handler）
	userHandler := handler.NewUserHandler(userService)
	orderHandler := handler.NewOrderHandler(orderService)
	adminHandler := handler.NewAdminHandler(adminService)

	// 7. 设置路由
	r := route.SetupRouter(
		userHandler,
		adminHandler,
		orderHandler,
	)
	// 8. 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    cfg.Server.Addr,
		Handler: r,
	}
	go func() { //启动服务器（非阻塞）
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 9. 监听服务器信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// 10. 先停止接收 HTTP 请求，并等待正在处理的请求退出。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server Shutdown Failed:%+v", err)
	}

	// 11. 停止撮合和事件监听。
	engine.Stop()
	orderService.Close()

	log.Println("Server exited properly")

}
