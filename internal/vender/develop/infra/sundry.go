package infra

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"go-vite-tailwind-admin/internal/infra/config"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"os"
	"path"
	"strings"
)

type TableInfo struct {
	TableName    string `json:"value"`
	TableComment string `json:"label"`
}

// ///////////////////////////////////////////////////
var RelationshipMap = map[string]field.RelationshipType{
	"HasOne":    field.HasOne,
	"HasMany":   field.HasMany,
	"BelongsTo": field.BelongsTo,
	"Many2Many": field.Many2Many,
}

// ////////////////////////////////////////////////
type MoldType string

const (
	MoldQuery MoldType = "query"
	MoldModel MoldType = "model"
)

func ParseMold(mold string) (MoldType, error) {
	switch strings.ToLower(mold) {
	case "query":
		return MoldQuery, nil
	case "model":
		return MoldModel, nil
	default:
		return "", errors.New("invalid mold type ")
	}
}

type AssociationsExtend struct {
	Many2many     string `json:"many2many,omitempty"`
	ReferencesKey string `json:"references_key"`
	ForeignKey    string `json:"foreign_key"`
}

func (e *AssociationsExtend) Value() (driver.Value, error) {
	if e == nil {
		return nil, nil
	}
	return json.Marshal(e)
}

func (e *AssociationsExtend) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSONB value: %v", value)
	}
	return json.Unmarshal(bytes, &e)
}

type AssociationsModel struct {
	ID                int                 `json:"id"`
	Relationship      string              `json:"relationship"`
	TableName         string              `json:"table_name"`
	RelationTableName string              `json:"relation_table_name"`
	Extend            *AssociationsExtend `json:"extend"`
	RelationFieldName string              `json:"relation_field_name"`
}

///model

func GetDalPath() string {
	return path.Join(config.RootPath, "internal", "dal")
}

func GetNewGenerator(db *gorm.DB) *gen.Generator {
	g := gen.NewGenerator(gen.Config{
		OutPath: path.Join(config.RootPath, "internal", "dal/query"),
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	g.UseDB(db)
	return g
}

// getFilesWithoutGenSuffix 获取目录下所有非.gen.go文件的基本名称
func GetFilesWithoutGenSuffix(dirPath string) ([]string, error) {
	var result []string
	// 读取目录内容
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue // 跳过子目录
		}
		filename := entry.Name()
		// 检查文件后缀是否为.gen.go
		if !strings.HasSuffix(filename, ".gen.go") {
			continue
		}
		// 去除文件扩展名
		nameWithoutExt := strings.TrimSuffix(filename, ".gen.go")
		result = append(result, nameWithoutExt)
	}

	return result, nil
}

func GetExistTables() ([]string, error) {
	modelPath := path.Join(config.RootPath, "internal", "dal", "model")
	suffix, err := GetFilesWithoutGenSuffix(modelPath)
	return suffix, err
}
func GetTag(tags string, key string) string {
	tagStr := strings.Split(tags, ";")
	var tagsArr = make(map[string]string)
	for _, tag := range tagStr {
		split := strings.Split(tag, ":")
		if len(split) != 2 {
			continue
		}
		tagsArr[split[0]] = split[1]
	}
	if v, ok := tagsArr[key]; !ok {
		return v
	}
	return ""
}
