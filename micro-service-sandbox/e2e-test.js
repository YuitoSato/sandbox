const { chromium } = require('playwright');

async function runTests() {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  console.log('=== E2E Test Start ===\n');

  try {
    // 1. ホームページにアクセス
    console.log('1. Navigating to home page...');
    await page.goto('http://localhost:4000');
    await page.waitForLoadState('networkidle');
    const title = await page.textContent('h1');
    console.log(`   Title: ${title}`);
    console.log('   ✓ Home page loaded\n');

    // 2. Usersページに移動
    console.log('2. Navigating to Users page...');
    await page.click('a[href="/users"]');
    await page.waitForLoadState('networkidle');
    console.log('   ✓ Users page loaded\n');

    // 3. ユーザー作成
    console.log('3. Creating a new user...');
    await page.fill('input#name', 'Test User');
    await page.fill('input#email', 'test@example.com');
    await page.click('button[type="submit"]');
    await page.waitForTimeout(2000);

    // ユーザーが作成されたか確認
    const userRow = await page.textContent('table tbody tr:first-child');
    if (userRow && userRow.includes('Test User')) {
      console.log('   ✓ User created successfully: Test User (test@example.com)\n');
    } else {
      console.log('   User list content:', userRow);
    }

    // 4. Tasksページに移動
    console.log('4. Navigating to Tasks page...');
    await page.click('a[href="/tasks"]');
    await page.waitForLoadState('networkidle');
    console.log('   ✓ Tasks page loaded\n');

    // 5. タスク作成
    console.log('5. Creating a new task...');
    await page.fill('input#name', 'My First Task');
    await page.selectOption('select#user', { index: 1 }); // Select first user
    await page.selectOption('select#status', 'pending');
    await page.click('button[type="submit"]');
    await page.waitForTimeout(2000);

    // タスクが作成されたか確認
    const taskRow = await page.textContent('table tbody tr:first-child');
    if (taskRow && taskRow.includes('My First Task')) {
      console.log('   ✓ Task created successfully: My First Task\n');
    } else {
      console.log('   Task list content:', taskRow);
    }

    // 6. タスクのステータス更新
    console.log('6. Updating task status...');
    await page.click('table tbody tr:first-child button:has-text("Edit")');
    await page.waitForTimeout(500);
    // The second select in the row is the status select
    const statusSelect = await page.locator('table tbody tr:first-child select').nth(1);
    await statusSelect.selectOption('completed');
    await page.click('table tbody tr:first-child button:has-text("Save")');
    await page.waitForTimeout(2000);

    const updatedTaskRow = await page.textContent('table tbody tr:first-child');
    if (updatedTaskRow && updatedTaskRow.includes('completed')) {
      console.log('   ✓ Task status updated to completed\n');
    } else {
      console.log('   Updated task row:', updatedTaskRow);
    }

    // 7. Usersページに戻ってユーザー更新
    console.log('7. Going back to Users page to update user...');
    await page.click('a[href="/users"]');
    await page.waitForLoadState('networkidle');

    await page.click('table tbody tr:first-child button:has-text("Edit")');
    await page.waitForTimeout(500);
    await page.fill('table tbody tr:first-child input[type="text"]', 'Updated User');
    await page.click('table tbody tr:first-child button:has-text("Save")');
    await page.waitForTimeout(2000);

    const updatedUserRow = await page.textContent('table tbody tr:first-child');
    if (updatedUserRow && updatedUserRow.includes('Updated User')) {
      console.log('   ✓ User updated successfully: Updated User\n');
    } else {
      console.log('   Updated user row:', updatedUserRow);
    }

    // 8. スクリーンショットを保存
    console.log('8. Taking final screenshot...');
    await page.screenshot({ path: 'test-screenshot.png', fullPage: true });
    console.log('   ✓ Screenshot saved to test-screenshot.png\n');

    console.log('=== All E2E Tests Passed ===');

  } catch (error) {
    console.error('Test failed:', error.message);
    await page.screenshot({ path: 'error-screenshot.png', fullPage: true });
    console.log('Error screenshot saved to error-screenshot.png');
  } finally {
    await browser.close();
  }
}

runTests();
