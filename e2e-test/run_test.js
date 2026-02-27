const puppeteer = require('puppeteer');
const fs = require('fs');
const path = require('path');

const delay = ms => new Promise(res => setTimeout(res, ms));

(async () => {
    console.log('启动浏览器...');
    const browser = await puppeteer.launch({ 
        headless: 'new', 
        args: ['--no-sandbox', '--disable-setuid-sandbox'] 
    });
    const page = await browser.newPage();
    await page.setViewport({ width: 1280, height: 800 });

    try {
        console.log('访问 http://localhost...');
        await page.goto('http://localhost', { waitUntil: 'networkidle2' });
        await delay(2000); 
        
        await page.screenshot({ path: path.join(__dirname, '01-login-page.png') });
        console.log('已截图 01-login-page.png');

        console.log('输入账号和密码...');
        await page.type('input[placeholder="用户名"]', 'testuser');
        await page.type('input[placeholder="密码"]', 'password123');

        console.log('点击登录按钮...');
        const buttons = await page.$$('button');
        for (const btn of buttons) {
            const text = await page.evaluate(el => el.textContent, btn);
            if (text.includes('登 录')) {
                await btn.click();
                break;
            }
        }

        console.log('等待页面加载仪表盘...');
        await delay(4000); 
        
        await page.screenshot({ path: path.join(__dirname, '02-dashboard.png') });
        console.log('已截图 02-dashboard.png');

        console.log('尝试进入账本详情或者创建新账本...');
        // Attempt to create a ledger or enter one
        const createBtn = await page.evaluateHandle(() => {
            const elements = Array.from(document.querySelectorAll('button, div, span'));
            return elements.find(el => el.textContent && el.textContent.includes('创建新账本') && el.clientWidth > 0);
        });
        
        if (createBtn) {
           await createBtn.click();
           await delay(1000);
           await page.screenshot({ path: path.join(__dirname, '03-create-ledger.png') });
           console.log('已截图 03-create-ledger.png');
        }

        console.log('测试完成！');

    } catch (e) {
        console.error('测试过程中出现错误：', e);
        try {
            await page.screenshot({ path: path.join(__dirname, 'error-state.png') });
            console.log('已保留错误现场截图 error-state.png');
        } catch(err) {}
    } finally {
        await browser.close();
    }
})();
