package init

import (
	"os"

	config "ankillus/pkg/configuration"

	"gopkg.in/yaml.v2"
)

func (r *Entry) Save() error {

	buf, err := yaml.Marshal(r.Config)
	if err != nil {
		return err
	}

	return os.WriteFile(r.Path, buf, 0644)
}

func (r *Entry) Load() error {

	buf, err := os.ReadFile(r.Path)
	if err != nil {
		return err
	}

	c := &config.Configuration{}

	err = yaml.Unmarshal(buf, c)
	if err != nil {
		return err
	}

	r.Config = c

	return nil
}
