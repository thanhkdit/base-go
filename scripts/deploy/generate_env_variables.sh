#!/bin/bash
# Tạo danh sách các biến môi trường từ file .env.example
grep -o '^[A-Z0-9_]\+' .env.example > variables_list.txt
