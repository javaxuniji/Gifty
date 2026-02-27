const http = require('http');

const systemPrompt = `你是一个礼簿识别助手。请识别图片中的所有礼金记录。请务必将金额转换为纯阿拉伯数字(例如:将"伍佰"转换为500，"1,000"转换为1000)。忽略"元"、"整"等后缀。Confidence指识别置信度，取值0.0-1.0。
关键指令：返回的结果必须是一个合法的 JSON 对象，不要输出任何额外的标记语句。顶层结构必须包含 "items" 数组字段，例如：
{
  "items": [
    { "name": "张三", "amount": 200, "confidence": 0.95 }
  ]
}`;

const img = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=";

const payload = JSON.stringify({
    model: "docker.io/ai/qwen3-vl:2B-UD-Q4_K_XL",
    max_tokens: 1000,
    messages: [
        { role: "system", content: systemPrompt },
        {
            role: "user", content: [
                { type: "text", text: "请识别这张礼簿的记录，提取姓名和金额。请严格返回带有 items 列表的 json。" },
                { type: "image_url", image_url: { url: `data:image/jpeg;base64,${img}` } }
            ]
        }
    ],
    response_format: { type: "json_object" }
});

const req = http.request({
    hostname: 'localhost',
    port: 12434,
    path: '/v1/chat/completions',
    method: 'POST',
    headers: {
        'Content-Type': 'application/json',
        'Content-Length': Buffer.byteLength(payload)
    }
}, (res) => {
    console.log(`STATUS: ${res.statusCode}`);
    res.setEncoding('utf8');
    let raw = '';
    res.on('data', (chunk) => raw += chunk);
    res.on('end', () => console.log(`BODY: ${raw}`));
});

req.on('error', (e) => console.error(e));
req.write(payload);
req.end();
