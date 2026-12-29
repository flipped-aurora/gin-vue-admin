package response

type SysCaptchaResponse struct {
	CaptchaId     string `json:"captchaId"`     // 验证码唯一ID，登录提交时回传
	PicPath       string `json:"picPath"`       // Base64 编码的验证码图片 Data URL
	CaptchaLength int    `json:"captchaLength"` // 验证码字符长度
	OpenCaptcha   bool   `json:"openCaptcha"`   // 当前客户端IP是否需要校验验证码（未达防爆破阈值时为 false）
}
