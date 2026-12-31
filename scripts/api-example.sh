#!/bin/sh
set -eu
base=${SCHOOL_API_URL:-http://localhost:8080}/api/v1
suffix=$(date +%s)
extract_id() { python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])'; }
school=$(curl -fsS -H 'Content-Type: application/json' -d "{\"name\":\"第一学校\",\"code\":\"S$suffix\"}" "$base/schools" | extract_id)
curl -fsS "$base/schools/$school"
curl -fsS --get --data-urlencode 'name=第一' --data 'page=1&page_size=20' "$base/schools"
curl -fsS -X PATCH -H 'Content-Type: application/json' -d '{"address":"学校地址"}' "$base/schools/$school"
class=$(curl -fsS -H 'Content-Type: application/json' -d "{\"school_id\":\"$school\",\"grade\":\"一年级\",\"name\":\"一班\",\"code\":\"C001\"}" "$base/classes" | extract_id)
curl -fsS "$base/classes/$class"
curl -fsS --get --data "school_id=$school" --data-urlencode 'grade=一年级' "$base/classes"
curl -fsS -X PATCH -H 'Content-Type: application/json' -d '{"name":"实验班"}' "$base/classes/$class"
student=$(curl -fsS -H 'Content-Type: application/json' -d "{\"name\":\"张三\",\"student_no\":\"0001\",\"class_id\":\"$class\"}" "$base/students" | extract_id)
curl -fsS "$base/students/$student"
curl -fsS --get --data "school_id=$school&class_id=$class&student_no=0001" --data-urlencode 'name=张' "$base/students"
curl -fsS -X PATCH -H 'Content-Type: application/json' -d '{"name":"张小三"}' "$base/students/$student"
curl -fsS -X DELETE "$base/students/$student"
curl -fsS -X DELETE "$base/classes/$class"
curl -fsS -X DELETE "$base/schools/$school"
