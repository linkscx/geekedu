#!/bin/bash

# GeekEdu RabbitMQ 死信队列处理脚本
# 用于查看和处理死信队列中的消息

set -e

# 配置
RABBITMQ_HOST="${RABBITMQ_HOST:-localhost}"
RABBITMQ_PORT="${RABBITMQ_PORT:-15672}"
RABBITMQ_USER="${RABBITMQ_USER:-geekedu}"
RABBITMQ_PASSWORD="${RABBITMQ_PASSWORD:-geekedu123}"
RABBITMQ_VHOST="${RABBITMQ_VHOST:-geekedu}"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 死信队列列表
DLQ_QUEUES=(
    "geekedu.order.paid.dlq"
    "geekedu.user.registered.dlq"
    "geekedu.video.uploaded.dlq"
)

# 原队列映射
declare -A ORIGINAL_QUEUES
ORIGINAL_QUEUES["geekedu.order.paid.dlq"]="geekedu.order.paid"
ORIGINAL_QUEUES["geekedu.user.registered.dlq"]="geekedu.user.registered"
ORIGINAL_QUEUES["geekedu.video.uploaded.dlq"]="geekedu.video.uploaded"

# 原路由键映射
declare -A ROUTING_KEYS
ROUTING_KEYS["geekedu.order.paid.dlq"]="order.paid"
ROUTING_KEYS["geekedu.user.registered.dlq"]="user.registered"
ROUTING_KEYS["geekedu.video.uploaded.dlq"]="video.uploaded"

# API 基础 URL
API_URL="http://${RABBITMQ_HOST}:${RABBITMQ_PORT}/api"

# 函数：获取队列消息数量
get_queue_message_count() {
    local queue=$1
    local count=$(curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASSWORD}" \
        "${API_URL}/queues/${RABBITMQ_VHOST}/${queue}" | \
        jq -r '.messages // 0')
    echo "$count"
}

# 函数：查看所有死信队列状态
show_dlq_status() {
    echo -e "${GREEN}=== 死信队列状态 ===${NC}\n"

    local total_messages=0
    for queue in "${DLQ_QUEUES[@]}"; do
        local count=$(get_queue_message_count "$queue")
        total_messages=$((total_messages + count))

        if [ "$count" -gt 0 ]; then
            echo -e "${RED}[!] ${queue}: ${count} 条消息${NC}"
        else
            echo -e "${GREEN}[✓] ${queue}: ${count} 条消息${NC}"
        fi
    done

    echo ""
    if [ "$total_messages" -gt 0 ]; then
        echo -e "${YELLOW}总计: ${total_messages} 条消息需要处理${NC}"
    else
        echo -e "${GREEN}所有死信队列为空，无需处理${NC}"
    fi
}

# 函数：查看队列中的消息
view_messages() {
    local queue=$1
    local count=${2:-10}

    echo -e "${GREEN}=== 查看队列 ${queue} 的消息（最多 ${count} 条）===${NC}\n"

    local messages=$(curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASSWORD}" \
        -X POST \
        -H "Content-Type: application/json" \
        -d "{\"count\":${count},\"ackmode\":\"ack_requeue_true\",\"encoding\":\"auto\"}" \
        "${API_URL}/queues/${RABBITMQ_VHOST}/${queue}/get")

    if [ "$(echo "$messages" | jq '. | length')" -eq 0 ]; then
        echo -e "${YELLOW}队列为空${NC}"
        return
    fi

    echo "$messages" | jq -r '.[] |
        "----------------------------------------\n" +
        "消息 ID: \(.message_count)\n" +
        "路由键: \(.routing_key)\n" +
        "时间: \(.properties.timestamp // "N/A")\n" +
        "重试次数: \(.properties.headers."x-retry-count" // 0)\n" +
        "内容:\n\(.payload)\n"'
}

# 函数：将死信队列消息移回原队列
retry_messages() {
    local dlq=$1
    local count=${2:-1}
    local original_queue="${ORIGINAL_QUEUES[$dlq]}"
    local routing_key="${ROUTING_KEYS[$dlq]}"

    if [ -z "$original_queue" ]; then
        echo -e "${RED}错误: 未知的死信队列 ${dlq}${NC}"
        return 1
    fi

    echo -e "${YELLOW}准备将 ${count} 条消息从 ${dlq} 移回 ${original_queue}...${NC}"
    read -p "确认继续? (y/n) " -n 1 -r
    echo

    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "已取消"
        return 0
    fi

    # 获取消息
    local messages=$(curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASSWORD}" \
        -X POST \
        -H "Content-Type: application/json" \
        -d "{\"count\":${count},\"ackmode\":\"ack_requeue_false\",\"encoding\":\"auto\"}" \
        "${API_URL}/queues/${RABBITMQ_VHOST}/${dlq}/get")

    local message_count=$(echo "$messages" | jq '. | length')

    if [ "$message_count" -eq 0 ]; then
        echo -e "${YELLOW}队列为空，无消息可移动${NC}"
        return 0
    fi

    echo -e "${GREEN}获取到 ${message_count} 条消息，开始重新发布...${NC}"

    # 重新发布每条消息
    local success=0
    local failed=0

    echo "$messages" | jq -c '.[]' | while read -r msg; do
        local payload=$(echo "$msg" | jq -r '.payload')
        local properties=$(echo "$msg" | jq -c '.properties')

        # 重置重试次数
        properties=$(echo "$properties" | jq 'del(.headers."x-retry-count")')

        # 发布消息
        local result=$(curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASSWORD}" \
            -X POST \
            -H "Content-Type: application/json" \
            -d "{
                \"properties\": ${properties},
                \"routing_key\": \"${routing_key}\",
                \"payload\": $(echo "$payload" | jq -Rs .),
                \"payload_encoding\": \"string\"
            }" \
            "${API_URL}/exchanges/${RABBITMQ_VHOST}/geekedu.events/publish")

        if echo "$result" | jq -e '.routed == true' > /dev/null 2>&1; then
            success=$((success + 1))
            echo -e "${GREEN}✓ 消息已重新发布${NC}"
        else
            failed=$((failed + 1))
            echo -e "${RED}✗ 消息发布失败${NC}"
        fi
    done

    echo ""
    echo -e "${GREEN}完成: ${success} 成功, ${RED}${failed} 失败${NC}"
}

# 函数：清空死信队列
purge_queue() {
    local queue=$1

    echo -e "${RED}警告: 即将清空队列 ${queue}，所有消息将被永久删除！${NC}"
    read -p "确认继续? 输入队列名称以确认: " confirm

    if [ "$confirm" != "$queue" ]; then
        echo "已取消"
        return 0
    fi

    curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASSWORD}" \
        -X DELETE \
        "${API_URL}/queues/${RABBITMQ_VHOST}/${queue}/contents"

    echo -e "${GREEN}队列已清空${NC}"
}

# 函数：导出死信队列消息到文件
export_messages() {
    local queue=$1
    local output_file=${2:-"dlq_export_$(date +%Y%m%d_%H%M%S).json"}

    echo -e "${GREEN}导出队列 ${queue} 的消息到 ${output_file}...${NC}"

    local messages=$(curl -s -u "${RABBITMQ_USER}:${RABBITMQ_PASSWORD}" \
        -X POST \
        -H "Content-Type: application/json" \
        -d "{\"count\":1000,\"ackmode\":\"ack_requeue_true\",\"encoding\":\"auto\"}" \
        "${API_URL}/queues/${RABBITMQ_VHOST}/${queue}/get")

    echo "$messages" | jq '.' > "$output_file"

    local count=$(echo "$messages" | jq '. | length')
    echo -e "${GREEN}已导出 ${count} 条消息到 ${output_file}${NC}"
}

# 主菜单
show_menu() {
    echo ""
    echo -e "${GREEN}=== GeekEdu 死信队列管理工具 ===${NC}"
    echo "1. 查看所有死信队列状态"
    echo "2. 查看队列消息详情"
    echo "3. 重试死信队列消息（移回原队列）"
    echo "4. 导出死信队列消息到文件"
    echo "5. 清空死信队列（危险操作）"
    echo "0. 退出"
    echo ""
}

# 主程序
main() {
    while true; do
        show_menu
        read -p "请选择操作: " choice

        case $choice in
            1)
                show_dlq_status
                ;;
            2)
                echo "可用的死信队列:"
                for i in "${!DLQ_QUEUES[@]}"; do
                    echo "$((i+1)). ${DLQ_QUEUES[$i]}"
                done
                read -p "选择队列 (1-${#DLQ_QUEUES[@]}): " queue_idx
                queue_idx=$((queue_idx - 1))

                if [ $queue_idx -ge 0 ] && [ $queue_idx -lt ${#DLQ_QUEUES[@]} ]; then
                    read -p "查看多少条消息? (默认 10): " msg_count
                    msg_count=${msg_count:-10}
                    view_messages "${DLQ_QUEUES[$queue_idx]}" "$msg_count"
                else
                    echo -e "${RED}无效的选择${NC}"
                fi
                ;;
            3)
                echo "可用的死信队列:"
                for i in "${!DLQ_QUEUES[@]}"; do
                    echo "$((i+1)). ${DLQ_QUEUES[$i]}"
                done
                read -p "选择队列 (1-${#DLQ_QUEUES[@]}): " queue_idx
                queue_idx=$((queue_idx - 1))

                if [ $queue_idx -ge 0 ] && [ $queue_idx -lt ${#DLQ_QUEUES[@]} ]; then
                    read -p "重试多少条消息? (默认 1): " msg_count
                    msg_count=${msg_count:-1}
                    retry_messages "${DLQ_QUEUES[$queue_idx]}" "$msg_count"
                else
                    echo -e "${RED}无效的选择${NC}"
                fi
                ;;
            4)
                echo "可用的死信队列:"
                for i in "${!DLQ_QUEUES[@]}"; do
                    echo "$((i+1)). ${DLQ_QUEUES[$i]}"
                done
                read -p "选择队列 (1-${#DLQ_QUEUES[@]}): " queue_idx
                queue_idx=$((queue_idx - 1))

                if [ $queue_idx -ge 0 ] && [ $queue_idx -lt ${#DLQ_QUEUES[@]} ]; then
                    read -p "输出文件名 (默认自动生成): " output_file
                    export_messages "${DLQ_QUEUES[$queue_idx]}" "$output_file"
                else
                    echo -e "${RED}无效的选择${NC}"
                fi
                ;;
            5)
                echo "可用的死信队列:"
                for i in "${!DLQ_QUEUES[@]}"; do
                    echo "$((i+1)). ${DLQ_QUEUES[$i]}"
                done
                read -p "选择队列 (1-${#DLQ_QUEUES[@]}): " queue_idx
                queue_idx=$((queue_idx - 1))

                if [ $queue_idx -ge 0 ] && [ $queue_idx -lt ${#DLQ_QUEUES[@]} ]; then
                    purge_queue "${DLQ_QUEUES[$queue_idx]}"
                else
                    echo -e "${RED}无效的选择${NC}"
                fi
                ;;
            0)
                echo "再见！"
                exit 0
                ;;
            *)
                echo -e "${RED}无效的选择${NC}"
                ;;
        esac

        read -p "按回车键继续..."
    done
}

# 检查依赖
if ! command -v jq &> /dev/null; then
    echo -e "${RED}错误: 需要安装 jq 工具${NC}"
    echo "安装方法: sudo apt-get install jq  或  brew install jq"
    exit 1
fi

if ! command -v curl &> /dev/null; then
    echo -e "${RED}错误: 需要安装 curl 工具${NC}"
    exit 1
fi

# 运行主程序
main
