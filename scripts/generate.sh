#!/bin/sh
set -eu
[ "$(protoc --version)" = "libprotoc 36.2" ]
mkdir -p third_party/proto/google/api
for name in annotations http; do
 python3 - "$name" <<'PY'
import urllib.request,sys
name=sys.argv[1]
# Google API definitions are pinned to an immutable upstream commit.
url='https://raw.githubusercontent.com/googleapis/googleapis/9415ba048aa587b1b2df2b96fc00aa009c831597/google/api/'+name+'.proto'
urllib.request.urlretrieve(url,'third_party/proto/google/api/'+name+'.proto')
PY
done
protoc -I protocols -I third_party/proto --go_out=. --go_opt=module=github.com/mi991203/SchoolManagement --go-grpc_out=. --go-grpc_opt=module=github.com/mi991203/SchoolManagement --grpc-gateway_out=. --grpc-gateway_opt=module=github.com/mi991203/SchoolManagement --openapiv2_out=docs --openapiv2_opt=json_names_for_fields=false protocols/school/v1/school.proto
python3 scripts/openapi.py
