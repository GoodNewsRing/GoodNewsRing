// GitHub任务历史页面功能测试
// 测试点击行跳转到详情页面、清理日志等功能

const { test, expect } = require('@playwright/test');

// 测试配置
const BASE_URL = 'https://www.goodnewsring.online';
const ADMIN_EMAIL = 'admin@example.com'; // 需要替换为实际的管理员邮箱
const ADMIN_PASSWORD = 'admin123'; // 需要替换为实际的管理员密码

test.describe('GitHub任务历史页面功能测试', () => {
  let page;

  test.beforeAll(async ({ browser }) => {
    page = await browser.newPage();
    
    // 登录管理员账户
    await page.goto(`${BASE_URL}/login`);
    await page.fill('input[type="email"]', ADMIN_EMAIL);
    await page.fill('input[type="password"]', ADMIN_PASSWORD);
    await page.click('button[type="submit"]');
    
    // 等待登录成功，检查是否跳转到仪表板
    await expect(page).toHaveURL(new RegExp('.*/dashboard.*'));
  });

  test.afterAll(async () => {
    await page.close();
  });

  test('应该能够访问GitHub任务历史页面', async () => {
    // 导航到GitHub任务历史页面
    await page.goto(`${BASE_URL}/admin/scheduled-tasks/github/history`);
    
    // 验证页面标题
    await expect(page.locator('h2')).toContainText('GitHub定时任务历史记录');
    
    // 验证表格存在
    await expect(page.locator('.ant-table')).toBeVisible();
    
    // 验证页面按钮存在
    await expect(page.locator('button:has-text("刷新")')).toBeVisible();
    await expect(page.locator('button:has-text("清理所有日志")')).toBeVisible();
    await expect(page.locator('button:has-text("清理旧日志")')).toBeVisible();
  });

  test('应该能够点击表格行跳转到任务详情页面', async () => {
    // 确保在GitHub任务历史页面
    await page.goto(`${BASE_URL}/admin/scheduled-tasks/github/history`);
    
    // 等待表格加载
    await page.waitForSelector('.ant-table-tbody tr', { timeout: 10000 });
    
    // 获取第一行数据
    const firstRow = page.locator('.ant-table-tbody tr').first();
    await expect(firstRow).toBeVisible();
    
    // 获取第一行的任务ID（从任务名称列中提取）
    const taskIdText = await firstRow.locator('td').nth(0).locator('.ant-typography').last().textContent();
    const taskId = taskIdText.match(/ID: (\d+)/)?.[1];
    
    if (taskId) {
      // 点击第一行
      await firstRow.click();
      
      // 验证跳转到任务详情页面
      await expect(page).toHaveURL(new RegExp(`.*admin/scheduled-tasks/${taskId}.*`));
      
      // 验证详情页面内容
      await expect(page.locator('h2')).toBeVisible();
      await expect(page.locator('.ant-descriptions')).toBeVisible();
    } else {
      console.log('未找到任务ID，跳过跳转测试');
    }
  });

  test('应该能够清理所有GitHub任务日志', async () => {
    // 确保在GitHub任务历史页面
    await page.goto(`${BASE_URL}/admin/scheduled-tasks/github/history`);
    
    // 点击清理所有日志按钮
    await page.click('button:has-text("清理所有日志")');
    
    // 验证确认对话框出现
    await expect(page.locator('.ant-modal')).toBeVisible();
    await expect(page.locator('.ant-modal-title')).toContainText('确认清理所有日志');
    
    // 验证对话框内容
    await expect(page.locator('.ant-modal-body')).toContainText('此操作将删除所有GitHub任务的执行日志');
    
    // 点击确定按钮
    await page.click('.ant-modal-footer button.ant-btn-dangerous');
    
    // 等待操作完成，验证成功消息
    await expect(page.locator('.ant-message')).toContainText('清理成功');
    
    // 验证对话框关闭
    await expect(page.locator('.ant-modal')).not.toBeVisible();
  });

  test('应该能够清理旧日志', async () => {
    // 确保在GitHub任务历史页面
    await page.goto(`${BASE_URL}/admin/scheduled-tasks/github/history`);
    
    // 点击清理旧日志按钮
    await page.click('button:has-text("清理旧日志")');
    
    // 验证确认对话框出现
    await expect(page.locator('.ant-modal')).toBeVisible();
    await expect(page.locator('.ant-modal-title')).toContainText('确认清理旧日志');
    
    // 验证对话框内容
    await expect(page.locator('.ant-modal-body')).toContainText('此操作将删除一个月之前的所有任务日志');
    
    // 点击确定按钮
    await page.click('.ant-modal-footer button.ant-btn-dangerous');
    
    // 等待操作完成，验证成功消息
    await expect(page.locator('.ant-message')).toContainText('清理成功');
    
    // 验证对话框关闭
    await expect(page.locator('.ant-modal')).not.toBeVisible();
  });

  test('应该能够刷新页面数据', async () => {
    // 确保在GitHub任务历史页面
    await page.goto(`${BASE_URL}/admin/scheduled-tasks/github/history`);
    
    // 等待表格加载
    await page.waitForSelector('.ant-table-tbody', { timeout: 10000 });
    
    // 记录刷新前的数据
    const beforeRefresh = await page.locator('.ant-table-tbody tr').count();
    
    // 点击刷新按钮
    await page.click('button:has-text("刷新")');
    
    // 等待加载完成
    await page.waitForLoadState('networkidle');
    
    // 验证表格仍然存在（数据可能相同或不同）
    await expect(page.locator('.ant-table-tbody')).toBeVisible();
  });

  test('应该能够查看日志详情', async () => {
    // 确保在GitHub任务历史页面
    await page.goto(`${BASE_URL}/admin/scheduled-tasks/github/history`);
    
    // 等待表格加载
    await page.waitForSelector('.ant-table-tbody tr', { timeout: 10000 });
    
    // 查找并点击查看详情按钮
    const detailButton = page.locator('.ant-table-tbody tr').first().locator('button[title="查看详情"]');
    if (await detailButton.count() > 0) {
      await detailButton.click();
      
      // 验证详情模态框出现
      await expect(page.locator('.ant-modal')).toBeVisible();
      await expect(page.locator('.ant-modal-title')).toContainText('日志详情');
      
      // 验证详情内容
      await expect(page.locator('.ant-descriptions')).toBeVisible();
      
      // 关闭模态框
      await page.click('.ant-modal-footer button:has-text("关闭")');
      await expect(page.locator('.ant-modal')).not.toBeVisible();
    } else {
      console.log('未找到查看详情按钮，跳过详情测试');
    }
  });

  test('应该能够正确显示分页信息', async () => {
    // 确保在GitHub任务历史页面
    await page.goto(`${BASE_URL}/admin/scheduled-tasks/github/history`);
    
    // 等待表格加载
    await page.waitForSelector('.ant-table', { timeout: 10000 });
    
    // 验证分页组件存在
    await expect(page.locator('.ant-pagination')).toBeVisible();
    
    // 验证分页信息显示
    const paginationInfo = page.locator('.ant-pagination-total-text');
    if (await paginationInfo.count() > 0) {
      await expect(paginationInfo).toContainText('共');
      await expect(paginationInfo).toContainText('条');
    }
  });
});

// 导出测试配置
module.exports = {
  BASE_URL,
  ADMIN_EMAIL,
  ADMIN_PASSWORD
};
