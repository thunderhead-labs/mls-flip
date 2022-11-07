package main

import (
  "os"
  "encoding/json"
  "context"
  "database/sql"

  mTypes "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/models"

  "github.com/Mandala/go-log"
  _ "github.com/mattn/go-sqlite3"
  "github.com/thunderhead-labs/stflip/types"
)

var (
  logger = log.New(os.Stderr)
)

// load the MLS configuration from the path
func LoadConfig(path string) (*mTypes.MLSConfig, error) {
  file, err := os.Open(path)
  if err != nil {
    return nil, err
  }

  defer file.Close()

  decoder := json.NewDecoder(file)
  config := &mTypes.MLSConfig{}
  err = decoder.Decode(config)
  if err != nil {
    return nil, err
  }

  return config, nil
}

func main() {
  configPath := os.Args[1]
  ctx := context.Background()

  // create sqlite database
  db, err := sql.Open("sqlite3", "mls.db")
  if err != nil {
    logger.Fatal(err)
  }

  // execute "schema.sql" to create the tables
  db.Exec(models.Schema)

  config, err := LoadConfig(configPath)
  if err != nil {
    logger.Fatal(err)
  }

  minter := types.NewMinter(nil)

  // get burnerconfig
  burnerConfig := types.BurnerConfig{
    BurnerAddress: config.BurnerConfig.(map[string]interface{})["burner_address"].(string),
  }

  burner := types.NewBurner(nil, &burnerConfig)

  var m mTypes.Minter = minter
  var b mTypes.Burner = burner

  mls := mTypes.NewMLS(ctx, config, db, logger, m, b)

  minter.MLS = mls
  burner.MLS = mls

  mls.InitializeState()
}
