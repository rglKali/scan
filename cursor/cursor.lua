-- KEYS: none
-- ARGV: new_block_number, new_tx_index, new_log_index

local new_block = tonumber(ARGV[1])
local new_tx = tonumber(ARGV[2])
local new_log = tonumber(ARGV[3])

-- Fetch cursor hash
local cursor = redis.call("HGETALL", "scan:cursor")
local current_block, current_tx, current_log

if #cursor == 0 then
    -- initialize
    redis.call("HSET", "scan:cursor",
        "block", new_block,
        "tx", new_tx,
        "log", new_log
    )
    return 1
else
    -- HGETALL returns array: [field1, value1, field2, value2, ...]
    for i = 1, #cursor, 2 do
        if cursor[i] == "block" then current_block = tonumber(cursor[i+1]) end
        if cursor[i] == "tx" then current_tx = tonumber(cursor[i+1]) end
        if cursor[i] == "log" then current_log = tonumber(cursor[i+1]) end
    end
end

-- Block check
if new_block < current_block then
    return 0
elseif new_block > current_block then
    redis.call("HSET", "scan:cursor",
        "block", new_block,
        "tx", new_tx,
        "log", new_log
    )
    return 1
end

-- Tx check
if new_tx < current_tx then return 0 end
if new_tx > current_tx then
    redis.call("HSET", "scan:cursor",
        "tx", new_tx,
        "log", new_log
    )
    return 1
end

-- Log check
if new_log < current_log then return 0 end
if new_log > current_log then
    redis.call("HSET", "scan:cursor",
        "log", new_log
    )
    return 1
end

return 0