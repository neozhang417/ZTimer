// routes.go

package interfaces

import (
	"bytes"
	"context"
	"github.com/BitofferHub/pkg/constant"
	engine "github.com/BitofferHub/pkg/middlewares/gin"
	"github.com/BitofferHub/pkg/middlewares/log"
	"github.com/BitofferHub/ztimer/internal/service"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"time"
)

type Handler struct {
	zTimerService *service.ZTimerService
}

func NewHandler(s *service.ZTimerService) *Handler {
	return &Handler{
		zTimerService: s,
	}
}

func NewRouter(h *Handler) *gin.Engine {
	r := engine.NewEngine(engine.WithLogger(false))
	// 使用gin中间件
	r.Use(InfoLog())
	// 已保存的回调地址和旧客户端仍可能使用旧前缀。
	for _, prefix := range []string{"/ztimer", "/xtimer"} {
		project := r.Group(prefix)
		project.POST("/createTimer", h.CreateTimer)
		project.GET("/enableTimer", h.EnableTimer)
		project.POST("/callback", h.TestCallback)
	}
	return r
}

// InfoLog
//
//	@Author <a href="https://bitoffer.cn">狂飙训练营</a>
//	@Description: gin middleware for log request and reply
//	@return gin.HandlerFunc
func InfoLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		beginTime := time.Now()
		// ***** 1. get request body ****** //
		traceID := c.Request.Header.Get(constant.TraceID)
		body, _ := ioutil.ReadAll(c.Request.Body)
		c.Request.Body.Close() //  must close
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body))
		// ***** 2. set requestID for goroutine ctx ****** //
		// duration := float64(time.Since(beginTime)) / float64(time.Second)
		ctx := context.WithValue(context.Background(), constant.TraceID, traceID)
		log.InfoContextf(ctx, "ReqPath[%s]-Cost[%v]\n", c.Request.URL.Path, time.Since(beginTime))
	}
}
