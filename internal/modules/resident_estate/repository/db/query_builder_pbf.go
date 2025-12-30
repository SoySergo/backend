package residentEstateRepoDB

import (
	"strconv"
	"strings"

	"go.uber.org/zap"
)

type BaseQueryBuilder struct {
	parts  []string
	args   []interface{}
	logger *zap.Logger
}

func NewBaseQueryBuilder(logger *zap.Logger) *BaseQueryBuilder {
	return &BaseQueryBuilder{
		parts:  make([]string, 0),
		args:   make([]interface{}, 0),
		logger: logger,
	}
}

func (qb *BaseQueryBuilder) AddPart(part string) {
	qb.parts = append(qb.parts, part)
	qb.logger.Debug("Added query part", zap.String("part", part))
}

func (qb *BaseQueryBuilder) AddArg(arg interface{}) int {
	qb.args = append(qb.args, arg)
	argIndex := len(qb.args)
	qb.logger.Debug("Added query argument",
		zap.Int("index", argIndex),
		zap.Any("value", arg))
	return argIndex
}

func (qb *BaseQueryBuilder) GetPlaceholder() string {
	return "$" + strconv.Itoa(len(qb.args))
}

func (qb *BaseQueryBuilder) Build() (string, []interface{}) {
	query := strings.Join(qb.parts, " ")
	qb.logger.Debug("Final query built",
		zap.String("query", query),
		zap.Any("args", qb.args))
	return query, qb.args
}
