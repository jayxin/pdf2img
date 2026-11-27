#!/bin/bash

remotes=(
"github-jayxin git@jayxin.github.com:jayxin/pdf2img.git"
"github-objout git@objout.github.com:objout/pdf2img.git"
"codeberg-jayxin git@jayxin.codeberg.org:jayxin/pdf2img.git"
"gitea-jayxin git@jayxin.gitea:jayxin/pdf2img.git"
)

for remote in "${remotes[@]}"; do
  read shortname addr < <(echo "$remote" | awk -F' ' '{print $1, $2}' -)
  git remote | grep $shortname &> /dev/null
  if [ $? -eq 0 ] ; then
    echo "Skip existed $shortname"
    continue
  fi
  git remote add "$shortname" "$addr"
done
