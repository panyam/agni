# Sourced by exercises/enterprise.sh and exercises/multi_replica.sh. It makes a throwaway CA
# and starts goapplib's fake GitHub Enterprise Server (githubtest's cmd/fakegithub, agni issue
# 1841), so an exercise signs people in with no network and no GitHub account. Each function writes
# its files and logs under the folder it is given.

# exercise_host prints an address of this machine that a container on the docker network $1 reaches:
# the network's gateway on Linux, and this Mac's own address under Docker Desktop. EXERCISE_HOST
# overrides it, as CI sets it from kind-ingress's gateway.
exercise_host() {
  if [ -n "${EXERCISE_HOST:-}" ]; then
    echo "$EXERCISE_HOST"
    return
  fi
  case "$(uname -s)" in
    Linux) "${CONTAINER:-docker}" network inspect "$1" --format '{{range .IPAM.Config}}{{.Gateway}} {{end}}' | tr ' ' '\n' | grep -m1 '\.' ;;
    Darwin) ipconfig getifaddr en0 || ipconfig getifaddr en1 ;;
  esac
}

# exercise_ca makes a CA in $1 (ca.pem and ca.key) and a server certificate it signed for 127.0.0.1
# and localhost (server.pem and server.key). Both last $2 days, 1 by default. An exercise throws its
# CA away, and the team install keeps its own for a year.
exercise_ca() {
  local dir=$1 days=${2:-1}
  openssl req -x509 -newkey rsa:2048 -nodes -days "$days" -subj "/CN=exercise CA" \
    -keyout "$dir/ca.key" -out "$dir/ca.pem" 2>/dev/null
  openssl req -newkey rsa:2048 -nodes -subj "/CN=127.0.0.1" -keyout "$dir/server.key" -out "$dir/server.csr" 2>/dev/null
  printf 'subjectAltName=IP:127.0.0.1,DNS:localhost\n' >"$dir/san.ext"
  openssl x509 -req -in "$dir/server.csr" -CA "$dir/ca.pem" -CAkey "$dir/ca.key" -CAcreateserial -days "$days" \
    -extfile "$dir/san.ext" -out "$dir/server.pem" 2>/dev/null
}

# fake_github_start builds the fake from the checkout at $2 and starts it in $1 with the seed file
# $3. It listens on $4 too unless that is 127.0.0.1, over HTTPS with a certificate from $1/ca.pem,
# since oneauth refuses a plain-HTTP GitHub Enterprise host off loopback. It sets fake_pid, ctl (the
# fake's control URL on loopback, where /approve takes a device code) and ghes (the URL a server
# reaches it on), and returns 1 when the fake doesn't start.
fake_github_start() {
  local dir=$1 root=$2 seed=$3 host=$4 san listen=() answer
  if [ "$host" != 127.0.0.1 ]; then
    case "$host" in *[!0-9.]*) san=DNS:$host ;; *) san=IP:$host ;; esac
    openssl req -newkey rsa:2048 -nodes -subj "/CN=$host" -keyout "$dir/fake.key" -out "$dir/fake.csr" 2>/dev/null
    printf 'subjectAltName=%s\n' "$san" >"$dir/fake-san.ext"
    openssl x509 -req -in "$dir/fake.csr" -CA "$dir/ca.pem" -CAkey "$dir/ca.key" -CAcreateserial -days 1 \
      -extfile "$dir/fake-san.ext" -out "$dir/fake.pem" 2>/dev/null
    local fake_port
    fake_port=$(python3 -c 'import socket,sys; s=socket.socket(); s.bind((sys.argv[1],0)); print(s.getsockname()[1])' "$host")
    listen=(--listen "$host:$fake_port" --base-url "https://$host:$fake_port" --tls-cert "$dir/fake.pem" --tls-key "$dir/fake.key")
  fi
  (cd "$root" && go build -o "$dir/fakegithub" github.com/panyam/goapplib/storage/mounts/github/githubtest/cmd/fakegithub)
  local ctl_port
  ctl_port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')
  ctl=http://127.0.0.1:$ctl_port
  "$dir/fakegithub" --seed "$seed" --addr "127.0.0.1:$ctl_port" ${listen[@]+"${listen[@]}"} --hook-ca "$dir/ca.pem" >>"$dir/fakegithub.log" 2>&1 &
  fake_pid=$!
  for _ in $(seq 1 100); do
    curl -s -o /dev/null "$ctl/" && break
    sleep 0.1
  done
  answer=$(curl -s "$ctl/") || return 1
  fake_answer=$answer
  ghes=$(python3 -c 'import json,sys; print(json.loads(sys.argv[1])["web"])' "$answer")
}

# fake_github_approve approves the device code $2 as the fake's user $1, as a person typing the code
# at GitHub would.
fake_github_approve() {
  curl -s -f -o /dev/null -X POST "$ctl/approve" --data-urlencode "login=$1" --data-urlencode "code=$2"
}
