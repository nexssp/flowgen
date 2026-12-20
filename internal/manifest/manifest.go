package manifest

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

type Manifest struct {
	Package   string            `yaml:"package"`
	Namespace string            `yaml:"namespace"`
	Dir       string            `yaml:"dir"`
	Out       string            `yaml:"out"`
	Actions   map[string]Action `yaml:"actions"`
}

type Action struct {
	Name        string      `yaml:"name"`
	Description string      `yaml:"description"`
	Errors      []ErrorRule `yaml:"errors"`
}

type ErrorRule struct {
	Is      string `yaml:"is"`
	As      string `yaml:"as"`
	Kind    string `yaml:"kind"`
	Message string `yaml:"message"`
}

func Decode(r io.Reader) (*Manifest, error) {
	decoder := yaml.NewDecoder(r)
	decoder.KnownFields(true)
	var result Manifest
	if err := decoder.Decode(&result); err != nil {
		if errors.Is(err, io.EOF) {
			return &Manifest{Actions: map[string]Action{}}, nil
		}
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("decode manifest: multiple YAML documents are not supported")
		}
		return nil, fmt.Errorf("decode manifest trailing content: %w", err)
	}
	if result.Actions == nil {
		result.Actions = map[string]Action{}
	}
	for functionName, action := range result.Actions {
		if strings.TrimSpace(functionName) == "" {
			return nil, errors.New("manifest action function name is required")
		}
		for index, rule := range action.Errors {
			if (strings.TrimSpace(rule.Is) == "") == (strings.TrimSpace(rule.As) == "") {
				return nil, fmt.Errorf("manifest action %q error rule %d: specify exactly one of is or as", functionName, index+1)
			}
			if strings.TrimSpace(rule.Kind) == "" {
				return nil, fmt.Errorf("manifest action %q error rule %d: kind is required", functionName, index+1)
			}
			if strings.TrimSpace(rule.Message) == "" {
				return nil, fmt.Errorf("manifest action %q error rule %d: safe message is required", functionName, index+1)
			}
		}
	}
	return &result, nil
}
