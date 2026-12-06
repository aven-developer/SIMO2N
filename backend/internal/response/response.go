package response

import "github.com/gin-gonic/gin"

// Success mengirim balasan sukses dengan bentuk JSON yang sama seperti versi
// Laravel: {"status": "success", ...extra}. `extra` adalah pasangan
// key-value tambahan, mis. Success(c, 200, gin.H{"data": peserta}).
func Success(c *gin.Context, httpStatus int, extra gin.H) {
	body := gin.H{"status": "success"}
	for k, v := range extra {
		body[k] = v
	}
	c.JSON(httpStatus, body)
}

// Error mengirim balasan error dengan bentuk {"status": "error", "pesan": ...}.
func Error(c *gin.Context, httpStatus int, pesan string, errors any) {
	body := gin.H{"status": "error", "pesan": pesan}
	if errors != nil {
		body["errors"] = errors
	}
	c.JSON(httpStatus, body)
}
