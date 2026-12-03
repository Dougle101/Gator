package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const cfgFP = ".gatorconfig.json"
const defaultCFG = `{"db_url":"postgres://postgres:Postgres@localhost:5432/gator?sslmode=disable","current_user_name":""}` /* Confirm Read creates default config with these settings */

func get_fp() (fp string, e error) {
	fp, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Could not find home directory: %v\n", err)
	}
	return filepath.Join(fp, cfgFP), nil
}

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func write(c Config) error {
	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("Error encoding config into JSON: %v\n", err)
	}

	fp, err := get_fp()
	if err != nil {
		return err
	}

	err = os.WriteFile(fp, data, 0o600)
	if err != nil {
		return fmt.Errorf("Error writing file: %v\nThis may have caused a partial write, please check file integrity (located at %s).\n", err, fp)
	}
	return nil
}

func (c Config) SetUser(user string) error {
	c.CurrentUserName = user
	err := write(c)
	if err != nil {
		return err
	}
	return nil
}

func Read() (Config, error) {
	fp, err := get_fp()
	if err != nil {
		return Config{}, err
	}

	conf, err := os.ReadFile(fp)
	if err != nil {
		if os.IsNotExist(err) {
			err = os.WriteFile(fp, []byte(defaultCFG), 0o600)
			if err != nil {
				return Config{}, fmt.Errorf("Error creating default config: %v\nCheck for corrupt file at: %s\n", err, fp)
			}
			return Config{DbUrl: "postgres://postgres:Postgres@localhost:5432/gator?sslmode=disable", CurrentUserName: ""}, nil /* Check default config settings for variables */

		}
		return Config{}, fmt.Errorf("Error reading config file: %v\n", err)
	}

	var dec Config
	err = json.Unmarshal(conf, &dec)
	if err != nil {
		return Config{}, fmt.Errorf("Error decoding config file into struct: %v\n", err)
	}
	return dec, nil
}
