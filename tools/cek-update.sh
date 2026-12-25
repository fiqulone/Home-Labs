#!/usr/bin/env bash
set -eu -o pipefail
umask 077
if [[ $# != 1 || $1 != --all ]]; then
 echo 'Pemakaian: bash cek-update.sh --all (semua container, termasuk registry privat)' >&2
 exit 2
fi
docker buildx version >/dev/null
ids=$(docker ps -aq --no-trunc)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
touch "$scratch/rows"
digest='^sha256:[a-f0-9]{64}$'
declare -A cache
for id in $ids; do
 [[ $id =~ ^[a-f0-9]{64}$ ]] || exit 1
 row=$(docker container inspect --format '{"name":{{json .Name}},"image":{{json .Config.Image}},"current":{{json .Image}},"project":{{json (index .Config.Labels "com.docker.compose.project")}}}' "$id" | jq -ce '.name |= ltrimstr("/") | if (.project // "")=="" then .project=.name else . end')
 ref=$(jq -er .image <<<"$row")
 current=$(jq -er .current <<<"$row")
 state=unknown
 remote=""
 if [[ $ref == *@* || $ref == sha256:* || $ref =~ ^[0-9a-f]{12,64}$ ]]; then
   state=pinned
 elif [[ $ref =~ ^[a-zA-Z0-9][a-zA-Z0-9./_:-]*$ && $current =~ $digest ]]; then
   platform=$(docker image inspect --format '{{.Os}}/{{.Architecture}}' "$current" || true)
   key="$ref/$platform"
   if [[ -z ${cache[$key]+yes} && $platform =~ ^linux/(amd64|arm64)$ ]]; then
     manifest=$(timeout 40 docker buildx imagetools inspect --raw "$ref" || true)
     if jq -e '.manifests' <<<"$manifest" >/dev/null 2>&1; then
       child=$(jq -er --arg p "$platform" '[.manifests[]|select((.platform.os+"/"+.platform.architecture)==$p)]|select(length==1)|.[0].digest' <<<"$manifest" || true)
       manifest=""
       if [[ $child =~ $digest ]]; then
         repo=$ref
         if [[ ${repo##*/} == *:* ]]; then repo=${repo%:*}; fi
         manifest=$(timeout 40 docker buildx imagetools inspect --raw "$repo@$child" || true)
       fi
     fi
     cache[$key]=$(jq -er '.config.digest // empty' <<<"$manifest" || true)
   fi
   remote=${cache[$key]:-}
   if [[ $remote =~ $digest ]]; then
     if [[ $remote == "$current" ]]; then state=same; else state=update; fi
   else remote=""; fi
 fi
 jq -c --arg status "$state" --arg remote "$remote" '.+{status:$status,remote:$remote}' <<<"$row" >>"$scratch/rows"
done
jq -s '{format:"hl-images-1",checkedAt:(now|todate),containers:.}' "$scratch/rows"
