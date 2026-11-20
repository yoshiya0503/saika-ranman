// Package validation は「入力が悪い」ことを表すエラーと、validate タグの検証。
package validation

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/samber/lo"
)

// Error は入力に起因する失敗。ErrorHandler が 400 にする。
// Fields があれば項目ごとの理由 ({"slug": "required"}) を、なければ Message を返す。
type Error struct {
	Message string
	Fields  map[string]string
}

func Errorf(format string, args ...any) *Error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

func (e *Error) Error() string {
	if len(e.Fields) == 0 {
		return e.Message
	}
	keys := lo.Keys(e.Fields)
	sort.Strings(keys)
	parts := lo.Map(keys, func(k string, _ int) string { return k + ": " + e.Fields[k] })
	return "validation failed: " + strings.Join(parts, ", ")
}

// Normalizer を満たす入力は、検証の前に Normalize が呼ばれる (前後の空白を落とす、空の行を捨てる、など)。
type Normalizer interface {
	Normalize()
}

// StructValidator は fiber.Config.StructValidator に渡す。fiber の c.Bind().Body() がバインド後に自動で呼ぶ。
type StructValidator struct {
	validate *validator.Validate
}

func New() *StructValidator {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	for tag, check := range map[string]func(string) bool{"slug": IsSlug, "color": IsColor} {
		if err := v.RegisterValidation(tag, func(fl validator.FieldLevel) bool { return check(fl.Field().String()) }); err != nil {
			panic(err)
		}
	}
	return &StructValidator{validate: v}
}

func (v *StructValidator) Validate(out any) error {
	if n, ok := out.(Normalizer); ok {
		n.Normalize()
	}
	err := v.validate.Struct(out)
	if err == nil {
		return nil
	}
	var ves validator.ValidationErrors
	if !errors.As(err, &ves) {
		return err
	}
	// fe.Field() は入れ子や埋め込みの構造体でも末尾の名前だけを返す
	fields := lo.SliceToMap(ves, func(fe validator.FieldError) (string, string) {
		if p := fe.Param(); p != "" {
			return fe.Field(), fmt.Sprintf("%s=%s", fe.Tag(), p)
		}
		return fe.Field(), fe.Tag()
	})
	return &Error{Fields: fields}
}

// URL に使う名前。英小文字と数字を、ハイフンでつないだもの (suu-tenka)。
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func IsSlug(s string) bool {
	return len(s) <= 64 && slugPattern.MatchString(s)
}

// 色は #rrggbb だけ (#rgb や色の名前は受け付けない)。
var colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func IsColor(s string) bool {
	return colorPattern.MatchString(s)
}
