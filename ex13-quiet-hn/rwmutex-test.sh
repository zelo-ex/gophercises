# !/bin/sh
for i in $(seq 10); do curl -s localhost:3000 > /dev/null & done
wait
