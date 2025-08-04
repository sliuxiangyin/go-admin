package validate

import (
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"regexp"
)

type MobileValidate struct {
	base       *BaseValidate
	phoneRegex *regexp.Regexp
}

func NewMobileValidate(base *BaseValidate) *MobileValidate {
	return &MobileValidate{
		base:       base,
		phoneRegex: regexp.MustCompile(`^1[3-9]\d{9}$`),
	}
}

func (m *MobileValidate) register() {
	_ = m.base.validate.RegisterValidation("mobile", m.mobileValidator)

	// 注册翻译器
	_ = m.base.validate.RegisterTranslation("mobile", trans, func(ut ut.Translator) error {
		return ut.Add("mobile", "{0}格式错误 ", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("mobile", fe.Field())
		return t
	})
}
func (m *MobileValidate) mobileValidator(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	return m.phoneRegex.MatchString(phone)
}
