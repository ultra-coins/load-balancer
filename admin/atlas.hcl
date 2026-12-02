// Atlas config. The schema is what the GORM models say, plus the foreign keys
// that cmd/atlas-loader adds.
data "external_schema" "gorm" {
  program = ["go", "run", "./cmd/atlas-loader"]
}

// env "gorm" is for hosts with docker; env "devcontainer" is for the devcontainer,
// which has no docker and uses the compose postgres service as the dev database;
// env "ci" uses the postgres service of the CI job.
locals {
  migration_dir = "file://migrations"
  diff_format   = "{{ sql . \"  \" }}"
}

env "gorm" {
  src = data.external_schema.gorm.url
  dev = "docker://postgres/18/dev?search_path=public"
  migration {
    dir = local.migration_dir
  }
  format {
    migrate {
      diff = local.diff_format
    }
  }
}

env "devcontainer" {
  src = data.external_schema.gorm.url
  dev = "postgres://admin:password@postgres:5432/atlas_dev?sslmode=disable&search_path=public"
  migration {
    dir = local.migration_dir
  }
  format {
    migrate {
      diff = local.diff_format
    }
  }
}

env "ci" {
  src = data.external_schema.gorm.url
  dev = "postgres://admin:password@localhost:5432/atlas_dev?sslmode=disable&search_path=public"
  migration {
    dir = local.migration_dir
  }
  format {
    migrate {
      diff = local.diff_format
    }
  }
}
