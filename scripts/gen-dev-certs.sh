#!/bin/sh
# Writes the CA and the xds server/envoy client certificates of the xDS mTLS to
# certs/. Does nothing if all of them exist.
set -eu
dir="$(dirname "$0")/../certs"
[ -f "$dir/ca.crt" ] && [ -f "$dir/xds.crt" ] && [ -f "$dir/envoy.crt" ] && exit 0
rm -rf "$dir"
mkdir -p "$dir"
cd "$dir"

openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 3650 \
	-subj "/CN=load-balancer-dev-ca" -keyout ca.key -out ca.crt 2>/dev/null

issue() { # name subject-alt-name extended-key-usage
	openssl req -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes \
		-subj "/CN=$1" -keyout "$1.key" -out "$1.csr" 2>/dev/null
	printf 'subjectAltName=%s\nextendedKeyUsage=%s\n' "$2" "$3" >"$1.ext"
	openssl x509 -req -in "$1.csr" -CA ca.crt -CAkey ca.key -CAcreateserial -days 3650 \
		-extfile "$1.ext" -out "$1.crt" 2>/dev/null
	rm "$1.csr" "$1.ext"
}
issue xds DNS:xds serverAuth
issue envoy DNS:envoy clientAuth

# The containers run as other users than the owner of this directory.
chmod 644 ./*.crt ./*.key
