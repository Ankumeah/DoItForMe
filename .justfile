default: run

set dotenv-filename := ".env"

run:
  CGO_ENABLED=0 go run .

ci ci = "":
  #! /bin/sh

  if test -n '{{ ci }}'; then
    echo 'CI = true'
    export CI=true
  fi

  ./.ci.sh
