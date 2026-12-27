#!/bin/sh
set -e

PRIVATE_KEY="${JWT_PRIVATE_KEY_PATH:-storage/private/keys/private.pem}"
PUBLIC_KEY="${JWT_PUBLIC_KEY_PATH:-storage/private/keys/public.pem}"
PASSPHRASE="${JWT_PASSPHRASE_PATH:-storage/private/keys/passphrase}"

if [ ! -f "$PRIVATE_KEY" ] || [ ! -f "$PUBLIC_KEY" ] || [ ! -f "$PASSPHRASE" ]; then
    echo "JWT keys not found, generating..."
    /genkey -f
fi

# Start busybox crond in background (-f = foreground would block, -l 8 = log level notice)
crond -l 8
echo "crond started"

exec /server
