module github.com/confighub/go-yaml/v3

go 1.16

// these tags come from gopkg.in/yaml.v3
// they cannot be installed from go.yaml.in/yaml/v3 as it doesn't match
// so they are invalid and are retracted.
retract [v3.0.0, v3.0.1] // v3.0.2 is the first one with go.yaml.in/yaml/v3 module.

// The tests import the package as go.yaml.in/yaml/v3, the path a module that uses this fork
// replaces, so that they build there too. Here that path is this module.
require go.yaml.in/yaml/v3 v3.0.6

replace go.yaml.in/yaml/v3 => ./
