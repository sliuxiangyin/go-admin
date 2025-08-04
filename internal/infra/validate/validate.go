package validate

import (
	"errors"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zh_translations "github.com/go-playground/validator/v10/translations/zh"
	"gorm.io/gorm"
	"reflect"
)

type RegisterValidate interface {
	register()
}
type BaseValidate struct {
	db       *gorm.DB
	validate *validator.Validate
	trans    ut.Translator
}

func NewBaseValidate(validate *validator.Validate, trans ut.Translator, db *gorm.DB) *BaseValidate {
	return &BaseValidate{
		db:       db,
		trans:    trans,
		validate: validate,
	}
}

var trans ut.Translator

// Init 修改返回值：同时返回验证器和翻译器
func Init(db *gorm.DB) *validator.Validate {

	zhCh := zh.New()

	validate := validator.New()

	// 注册label标签作为字段名
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		return fld.Tag.Get("label") // 直接返回label标签值
	})
	uni := ut.New(zhCh)
	trans, _ = uni.GetTranslator("zh") // 保存翻译器到包级变量

	base := NewBaseValidate(validate, trans, db)

	NewMobileValidate(base).register()
	NewUniqueDbValidate(base).register()

	_ = zh_translations.RegisterDefaultTranslations(validate, trans)

	return validate
}

// TranslateError 新增：错误翻译函数（在业务层调用）
func TranslateError(err error) string {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) {
		for _, e := range errs {
			return e.Translate(trans) // 使用翻译器转换错误信息
		}
	}
	return err.Error()
}
