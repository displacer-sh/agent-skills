package gen

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"

	"go.yaml.in/yaml/v3"
)

// Owner is who publishes the bundle.
type Owner struct {
	Name string `yaml:"name" json:"name"`
	URL  string `yaml:"url,omitempty" json:"url,omitempty"`
}

// Catalog is catalog.yaml: what the bundle of skills is called in the
// manifests that carry it.
type Catalog struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Version     string   `yaml:"version"`
	Owner       Owner    `yaml:"owner"`
	Homepage    string   `yaml:"homepage"`
	Repository  string   `yaml:"repository"`
	License     string   `yaml:"license"`
	Keywords    []string `yaml:"keywords"`
}

var (
	kebabRE  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	semverRE = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
)

// LoadCatalog reads and checks catalog.yaml.
func LoadCatalog(path string) (Catalog, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, err
	}
	var c Catalog
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return Catalog{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.check(); err != nil {
		return Catalog{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

func (c Catalog) check() error {
	var errs []error
	if !kebabRE.MatchString(c.Name) {
		errs = append(errs, fmt.Errorf("name %q must be kebab-case", c.Name))
	}
	if c.Description == "" {
		errs = append(errs, errors.New("description is required"))
	}
	if !semverRE.MatchString(c.Version) {
		errs = append(errs, fmt.Errorf("version %q must be semver, such as 1.2.3", c.Version))
	}
	if c.Owner.Name == "" {
		errs = append(errs, errors.New("owner.name is required"))
	}
	return errors.Join(errs...)
}
