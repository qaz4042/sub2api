#!/bin/sh
set -eu

cd -- "$(dirname -- "$0")"
exec make deploy-my4g
