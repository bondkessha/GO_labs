#!/bin/sh
set -eu
umask 077
openssl req -x509 -newkey rsa:2048 -nodes -keyout ca.key -out ca.crt -days 30 -subj /CN=LabCA
for role in server client; do
 openssl req -newkey rsa:2048 -nodes -keyout "$role.key" -out "$role.csr" -subj /CN=localhost
 if [ "$role" = server ]; then printf 'subjectAltName=DNS:localhost\nextendedKeyUsage=serverAuth\n' > "$role.ext"; else printf 'extendedKeyUsage=clientAuth\n' > "$role.ext"; fi
 openssl x509 -req -in "$role.csr" -CA ca.crt -CAkey ca.key -CAcreateserial -out "$role.crt" -days 30 -extfile "$role.ext"
done
