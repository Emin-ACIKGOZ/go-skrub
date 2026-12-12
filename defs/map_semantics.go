// SPDX-License-Identifier: MIT

package defs

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"

	"github.com/Emin-ACIKGOZ/go-skrub/chains"
	"github.com/Emin-ACIKGOZ/go-skrub/internal/tagparser"
	"github.com/Emin-ACIKGOZ/go-skrub/pkg/core"
)

// buildMapTemplateWithSemantics builds a map template that distinguishes
// map-level constraints (before dive) from key/value element tags.
func buildMapTemplateWithSemantics(result tagparser.ParseResult, mapType reflect.Type) (core.Template, error) {
	keyType := mapType.Key()
	valType := mapType.Elem()

	diveIdx := -1
	for i, t := range result.Tags {
		if t.Name == tagDive {
			diveIdx = i
			break
		}
	}

	levelTags := result.Tags
	var valueTags []tagparser.Tag
	if diveIdx >= 0 {
		levelTags = result.Tags[:diveIdx]
		valueTags = result.Tags[diveIdx+1:]
	}

	constraints, err := parseMapConstraints(levelTags)
	if err != nil {
		return nil, err
	}

	var keyTpl core.Template
	if result.HasKeys && len(result.KeyTags) > 0 {
		keyTpl, err = buildTemplateFromTag(reconstructTagString(result.KeyTags, result), keyType)
		if err != nil {
			return nil, err
		}
	}

	var valTpl core.Template
	if diveIdx >= 0 {
		valTpl, err = buildMapValueTemplate(result, valueTags, valType)
		if err != nil {
			return nil, err
		}
	}

	tpl := core.Template(&semanticMapTemplate{
		keyTpl:      keyTpl,
		valTpl:      valTpl,
		constraints: constraints,
	})
	return wrapControlTags(tpl, levelTags)
}

func buildMapValueTemplate(result tagparser.ParseResult, valueTags []tagparser.Tag, valType reflect.Type) (core.Template, error) {
	if result.HasOrGroups {
		if len(valueTags) > 0 {
			return nil, errors.New("mixing OR alternatives with comma-separated map value tags after dive is not supported")
		}
		return buildOrTemplate(result, func(tags []tagparser.Tag) (core.Template, error) {
			return buildTemplateFromTag(reconstructTagString(tags, result), valType)
		})
	}
	if len(valueTags) == 0 {
		return nil, nil
	}
	return buildTemplateFromTag(reconstructTagString(valueTags, result), valType)
}

func parseMapConstraints(tags []tagparser.Tag) (chains.MapConstraints, error) {
	var c chains.MapConstraints
	for _, t := range tags {
		switch t.Name {
		case tagRequired:
			c.Required = true
		case tagMin, tagGte:
			n, err := strconv.Atoi(t.Param)
			if err != nil {
				return c, fmt.Errorf("invalid %s parameter %q: %w", t.Name, t.Param, err)
			}
			c.MinLen, c.HasMin = n, true
		case tagMax, tagLte:
			n, err := strconv.Atoi(t.Param)
			if err != nil {
				return c, fmt.Errorf("invalid %s parameter %q: %w", t.Name, t.Param, err)
			}
			c.MaxLen, c.HasMax = n, true
		case "len":
			n, err := strconv.Atoi(t.Param)
			if err != nil {
				return c, fmt.Errorf("invalid len parameter %q: %w", t.Param, err)
			}
			c.MinLen, c.HasMin, c.MaxLen, c.HasMax = n, true, n, true
		case "omitempty", "omitnil", "omitzero", "isdefault":
			// Handled by wrapControlTags.
		default:
			return c, fmt.Errorf("validation tag %q is not valid on a map without dive", t.Name)
		}
	}
	return c, nil
}

type semanticMapTemplate struct {
	keyTpl      core.Template
	valTpl      core.Template
	constraints chains.MapConstraints
}

func (m *semanticMapTemplate) Bind(target any, name string) core.Rule {
	return &semanticMapBinding{
		keyTpl:      m.keyTpl,
		valTpl:      m.valTpl,
		constraints: m.constraints,
		target:      target,
		name:        name,
	}
}

type semanticMapBinding struct {
	keyTpl      core.Template
	valTpl      core.Template
	constraints chains.MapConstraints
	target      any
	name        string
}

func (m *semanticMapBinding) Validate(ctx *core.Context) error {
	return chains.NewMapRuleWithConstraints(m.keyTpl, m.valTpl, m.target, m.name, m.constraints).Validate(ctx)
}
