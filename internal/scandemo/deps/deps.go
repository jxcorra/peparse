// Package deps is part of a scanner benchmark. It pulls in dependencies with
// known CVEs to compare dependency scanning. DO NOT MERGE, DO NOT USE.
package deps

import (
	jwt "github.com/dgrijalva/jwt-go"
	yaml "gopkg.in/yaml.v2"
)

// CASE: DEP-JWT-1 | bad | github.com/dgrijalva/jwt-go v3.2.0 (CVE-2020-26160)
func ParseToken(token string, key []byte) (*jwt.Token, error) {
	return jwt.Parse(token, func(*jwt.Token) (interface{}, error) {
		return key, nil
	})
}

// CASE: DEP-YAML-1 | bad | gopkg.in/yaml.v2 v2.2.2 (CVE-2019-11254 and others)
func ParseConfig(data []byte) (map[string]interface{}, error) {
	config := map[string]interface{}{}

	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return config, nil
}
