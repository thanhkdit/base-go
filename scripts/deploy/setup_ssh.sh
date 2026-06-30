#!/bin/bash
set -e  # Dừng nếu có lỗi

# Cấu hình SSH
mkdir -p ~/.ssh
echo "$SSH_PRIVATE_KEY" > ~/.ssh/id_rsa
chmod 600 ~/.ssh/id_rsa

# Cài đặt known_hosts để tăng bảo mật
ssh-keyscan -H 54.251.61.138 >> ~/.ssh/known_hosts
ssh-keyscan -H 103.172.237.78 >> ~/.ssh/known_hosts
