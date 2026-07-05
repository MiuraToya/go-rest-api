#!/bin/sh
unset GOROOT
export PATH="/Users/miuratouya/.local/share/mise/installs/go/1.26.4/bin:$PATH"
exec /Users/miuratouya/.local/share/mise/installs/go/1.26.4/bin/gopls "$@"
