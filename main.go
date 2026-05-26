package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	baseStoragePath = "D:/IPhoneStorage"
	securePassword  = "@Hieu0981253387" // Mật khẩu của bạn
)

// Middleware kiểm tra mật khẩu qua Cookie để duy trì đăng nhập trên trình duyệt
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookiePass, _ := c.Cookie("auth_token")
		formPass := c.PostForm("password")

		if cookiePass == securePassword || formPass == securePassword {
			c.Next()
		} else {
			// Thay vì trả về JSON, trả về một trang HTML nhỏ tự động hiện Popup thông báo
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.String(http.StatusUnauthorized, `
				<script src="https://cdn.jsdelivr.net/npm/sweetalert2@11"></script>
				<script>
					window.onload = function() {
						Swal.fire({
							icon: 'error',
							title: 'Truy cập bị chặn',
							text: 'Bạn cần nhập mật khẩu để xem thư viện!',
							confirmButtonText: 'Quay lại',
							confirmButtonColor: '#007AFF'
						}).then(() => {
							window.location.href = "/";
						});
					};
				</script>
			`)
			c.Abort()
		}
	}
}

func main() {
	r := gin.Default()
	r.MaxMultipartMemory = 1000 << 20
	r.LoadHTMLFiles("index.html")

	// Trang chủ - Ai cũng vào được để thấy form đăng nhập/upload
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// Route xử lý Đăng nhập (để lưu Cookie cho trình duyệt)
	r.POST("/login", func(c *gin.Context) {
		pass := c.PostForm("password")
		if pass == securePassword {
			// Lưu mật khẩu vào Cookie trong 30 ngày để không phải nhập lại nhiều lần
			c.SetCookie("auth_token", securePassword, 3600*24*30, "/", "", false, true)
			c.JSON(http.StatusOK, gin.H{"status": "success"})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "error"})
		}
	})

	// Nhóm các đường dẫn cần bảo vệ
	authorized := r.Group("/")
	authorized.Use(AuthRequired())
	{
		// Chỉ khi có mật khẩu mới xem được thư mục này
		authorized.StaticFS("/view", http.Dir(baseStoragePath))

		// Xử lý upload
		authorized.POST("/upload", func(c *gin.Context) {
			form, _ := c.MultipartForm()
			files := form.File["myFiles"]
			now := time.Now()
			subDir := filepath.Join(now.Format("2006-01"), now.Format("02"))
			fullPath := filepath.Join(baseStoragePath, subDir)
			os.MkdirAll(fullPath, os.ModePerm)

			for _, file := range files {
				fileName := fmt.Sprintf("%s_%s", now.Format("150405"), filepath.Base(file.Filename))
				c.SaveUploadedFile(file, filepath.Join(fullPath, fileName))
			}
			c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Đã sao lưu thành công!"})
		})
	}

	r.Run(":8080")
}
