#!/bin/bash

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

FILES=(
    "main.go"
    "FISHER_Mainnet.go"
    "fisher-cosmos-full.go"
    "mint-10million.go"
)

echo -e "${BLUE}================================${NC}"
echo -e "${GREEN}Запуск всех Go файлов${NC}"
echo -e "${BLUE}================================${NC}"

for file in "${FILES[@]}"; do
    if [ -f "$file" ]; then
        echo -e "${YELLOW}Запуск $file...${NC}"
        echo -e "${BLUE}--------------------------------${NC}"
        
        go run "$file"
        
        if [ $? -eq 0 ]; then
            echo -e "${GREEN}✓ $file выполнен успешно${NC}"
        else
            echo -e "${RED}✗ Ошибка при выполнении $file${NC}"
        fi
        
        echo -e "${BLUE}--------------------------------${NC}\n"
    else
        echo -e "${RED}Файл $file не найден, пропускаем...${NC}\n"
    fi
done

echo -e "${GREEN}Все скрипты выполнены${NC}"
