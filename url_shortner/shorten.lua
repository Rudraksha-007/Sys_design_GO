local codes = {}
local MAX_CODES = 20000

local READ_PERCENT = 80
local seq = 0

local headers = {
    ["Content-Type"] = "application/json"
}

function init(args)
    local ptr = tonumber(tostring({}):match("0x(%x+)"), 16) or 0
    math.randomseed((os.time() + ptr) % 2147483647)
end

function request()

    -- 80% GET, 20% POST
    if #codes > 0 and math.random(100) <= READ_PERCENT then

        local code = codes[math.random(#codes)]

        return wrk.format("GET", "/" .. code)

    end

    -- Generate a random URL
    seq = seq + 1

    local original_url = string.format(
        "https://example.com/wrk/%d/%d/%08x",
        os.time(),
        seq,
        math.random(0, 0x7fffffff)
    )

    local body = '{"url":"' .. original_url .. '"}'

    return wrk.format("POST", "/short", headers, body)
end

function response(status, response_headers, body)

    -- Capture successfully generated short URLs
    if status == 201 and body then

        local code = body:match(
            '"short_url"%s*:%s*"https://[^/]+/([^"]+)"'
        )

        if code then
            if #codes < MAX_CODES then
                codes[#codes + 1] = code
            else
                codes[math.random(MAX_CODES)] = code
            end
        end
    end
end