package model

import (
	"errors"
	"path"
	"strings"
	"time"

	"github.com/iancoleman/strcase"
)

type Config struct {
	ProjectName      string `yaml:"project_name"`
	PkgPath          string `yaml:"pkg_path"`
	PkgName          string `yaml:"pkg_name"`
	OutputFile       string `yaml:"output_file"`
	RedisNamespace   string `yaml:"redis_namespace"`
	Vars             []any
	StringVars       map[string]string        `yaml:"string_vars"`
	DurationVars     map[string]time.Duration `yaml:"duration_vars"`
	IntVars          map[string]int           `yaml:"int_vars"`
	BoolVars         map[string]bool          `yaml:"bool_vars"`
	ErrorWrapper     string                   `yaml:"error_wrapper"`
	ErrorWrapperType string                   `yaml:"error_wrapper_type"`
}

func (c Config) ToRedisKey(key string) string {
	namespace := c.RedisNamespace
	if namespace == "" {
		namespace = c.PkgName
	}
	return c.ProjectName + ":" + namespace + ":" + key
}

func (c Config) ToConstStr(key string) string {
	return "strKey" + ToPascalCase(key)
}

func (c Config) ToConstDuration(key string) string {
	return "durationKey" + ToPascalCase(key)
}

func (c Config) ToConstInt(key string) string {
	return "intKey" + ToPascalCase(key)
}

func (c Config) ToConstBool(key string) string {
	return "boolKey" + ToPascalCase(key)
}

func (c Config) Validate() error {
	if c.ErrorWrapper != "" && c.ErrorWrapperType == "" {
		return errors.New("error_wrapper_type must be set when error_wrapper is specified")
	}
	if c.ErrorWrapperType != "" && c.ErrorWrapperType != "with_message" && c.ErrorWrapperType != "without_message" {
		return errors.New("error_wrapper_type must be either 'with_message' or 'without_message'")
	}
	return nil
}

func (c Config) ErrorWrapperPkg() string {
	if c.ErrorWrapper == "" {
		return ""
	}
	return path.Base(c.ErrorWrapper)
}

func (c Config) WrapError(errVar, message string) string {
	if c.ErrorWrapper == "" {
		return errVar
	}
	pkg := c.ErrorWrapperPkg()
	if c.ErrorWrapperType == "with_message" {
		return pkg + ".Wrap(" + errVar + ", " + message + ")"
	}
	return pkg + ".Wrap(" + errVar + ")"
}

func ToPascalCase(s string) string {
	if !strings.Contains(s, "_") {
		if len(s) == 0 {
			return s
		}
		return strings.ToUpper(s[:1]) + s[1:]
	}
	return strcase.ToCamel(s)
}

func ToLowerCamelCase(s string) string {
	if !strings.Contains(s, "_") {
		if len(s) == 0 {
			return s
		}
		return strings.ToLower(s[:1]) + s[1:]
	}
	return strcase.ToLowerCamel(s)
}
