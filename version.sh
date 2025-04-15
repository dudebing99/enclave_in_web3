#!/bin/bash

# 初始化默认值
version="unknown version"
compile="unknown compiler"

# 检查 git 是否安装
if ! command -v git >/dev/null 2>&1; then
  echo "GIT not found!"
  exit 1
fi

# 检查 go 是否安装
if ! command -v go >/dev/null 2>&1; then
  echo "GO not found"
  exit 1
fi

# 获取 git 信息
if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  # 获取分支名、提交时间、短哈希
  commit_info=$(git log -1 --date=iso --pretty=format:"%cd @%h" -1 2>/dev/null)
  branch=$(git rev-parse --abbrev-ref HEAD 2>/dev/null)

  # 拼装版本信息
  version="${commit_info} on branch ${branch}"

  # 可选 tag 描述
  if describe=$(git describe --tags 2>/dev/null); then
    version="${version} @${describe}"
  fi
fi

# 获取构建时间和 go 版本信息
compile="$(date +"%F %T %z") by $(go version)"

echo "Version: $version"
echo "Compiler: $compile"

cat <<EOF | gofmt >utils/version.go
package utils

import "fmt"

const (
    Version = "$version"
    Compile = "$compile"
)

func PrintVersion() {
	fmt.Printf("\nVersion: %s\n", Version)
	fmt.Printf("Compiled: %s\n\n", Compile)
}

EOF
