// 全局变量
let currentUser = null;
let backendUrl = null;
let confFetchInterval = null;

// 页面加载时初始化
document.addEventListener('DOMContentLoaded', function () {
    initializeApp();
});

// 初始化应用
async function initializeApp() {
    await loadBackendConfig();
    checkAutoLogin();
}

// 加载后端配置
async function loadBackendConfig() {
    // 首先检查本地cookie中是否有后端URL
    let storedUrl = Cookies.get('backend_url');
    if (storedUrl) {
        backendUrl = storedUrl;
        console.log('使用cookie中的后端地址:', backendUrl);
        return true;
    }

    // 如果没有，从conf.json获取
    try {
        const response = await fetch('./conf.json');
        const config = await response.json();
        backendUrl = config.backend;
        // 保存到cookie，有效期30天
        Cookies.set('backend_url', backendUrl, { expires: 30 });
        console.log('从conf.json加载后端地址:', backendUrl);
        return true;
    } catch (error) {
        console.error('加载conf.json失败:', error);
        // 启动定时重试
        if (!confFetchInterval) {
            confFetchInterval = setInterval(() => {
                console.log('重试加载conf.json...');
                loadBackendConfig();
            }, 5000);
        }
        showMessage('无法连接到服务器配置，请检查网络连接', 'error');
        return false;
    }
}

// 停止重试配置加载
function stopConfRetry() {
    if (confFetchInterval) {
        clearInterval(confFetchInterval);
        confFetchInterval = null;
    }
}

// 检查自动登录
function checkAutoLogin() {
    const token = Cookies.get('auth_token');
    if (token) {
        // 验证token有效性
        getUserInfo(token).then(user => {
            currentUser = user;
            showDashboard();
        }).catch(() => {
            // token无效，清除cookie
            Cookies.remove('auth_token');
            showLogin();
        });
    } else {
        showLogin();
    }
}

// 获取用户信息（更新版 - 同时检查管理员权限）
async function getUserInfo(token) {
    const response = await fetch(`${backendUrl}/api/user/info`, {
        headers: {
            'Authorization': `Bearer ${token}`
        }
    });

    if (!response.ok) {
        throw new Error('获取用户信息失败');
    }

    const userInfo = await response.json();

    // 检查管理员权限
    try {
        const adminResponse = await fetch(`${backendUrl}/admin/health`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        // 如果/admin/health返回200，说明用户是管理员
        userInfo.is_admin = adminResponse.ok;
    } catch (error) {
        // 管理员接口调用失败，说明不是管理员
        userInfo.is_admin = false;
    }

    return userInfo;
}

// 显示消息
function showMessage(message, type = 'info') {
    const modalTitle = document.getElementById('modalTitle');
    const modalMessage = document.getElementById('modalMessage');

    switch (type) {
        case 'error':
            modalTitle.innerHTML = '<i class="fas fa-exclamation-circle text-danger"></i> 错误';
            break;
        case 'success':
            modalTitle.innerHTML = '<i class="fas fa-check-circle text-success"></i> 成功';
            break;
        case 'warning':
            modalTitle.innerHTML = '<i class="fas fa-exclamation-triangle text-warning"></i> 警告';
            break;
        default:
            modalTitle.innerHTML = '<i class="fas fa-info-circle text-info"></i> 提示';
    }

    modalMessage.innerHTML = message;
    const modal = new bootstrap.Modal(document.getElementById('messageModal'));
    modal.show();
}

// 显示加载动画
function showLoading() {
    const loader = document.createElement('div');
    loader.className = 'spinner-overlay';
    loader.id = 'loadingOverlay';
    loader.innerHTML = '<div class="spinner-border text-light" style="width: 3rem; height: 3rem;" role="status"><span class="visually-hidden">加载中...</span></div>';
    document.body.appendChild(loader);
}

// 隐藏加载动画
function hideLoading() {
    const loader = document.getElementById('loadingOverlay');
    if (loader) {
        loader.remove();
    }
}

// 更新导航栏（更新版 - 为管理员显示管理入口）
function updateNavbar() {
    const navMenu = document.getElementById('navMenu');
    if (currentUser) {
        let adminLink = '';
        if (currentUser.is_admin) {
            adminLink = `
                <li class="nav-item">
                    <a class="nav-link" href="#" onclick="showAdminPanel()">
                        <i class="fas fa-user-shield me-1"></i>管理
                    </a>
                </li>
            `;
        }

        navMenu.innerHTML = `
            ${adminLink}
            <li class="nav-item dropdown">
                <a class="nav-link dropdown-toggle" href="#" id="userDropdown" role="button" data-bs-toggle="dropdown">
                    <i class="fas fa-user-circle me-1"></i>${escapeHtml(currentUser.username)}
                </a>
                <ul class="dropdown-menu dropdown-menu-end">
                    <li><a class="dropdown-item" href="#" onclick="showUserInfo()"><i class="fas fa-id-card me-2"></i>个人信息</a></li>
                    <li><a class="dropdown-item" href="#" onclick="showBorrowHistory()"><i class="fas fa-history me-2"></i>借阅历史</a></li>
                    <li><hr class="dropdown-divider"></li>
                    <li><a class="dropdown-item text-danger" href="#" onclick="logout()"><i class="fas fa-sign-out-alt me-2"></i>退出登录</a></li>
                </ul>
            </li>
        `;
    } else {
        navMenu.innerHTML = `
            <li class="nav-item">
                <a class="nav-link" href="#" onclick="showLogin()">
                    <i class="fas fa-sign-in-alt me-1"></i>登录
                </a>
            </li>
            <li class="nav-item">
                <a class="nav-link" href="#" onclick="showRegister()">
                    <i class="fas fa-user-plus me-1"></i>注册
                </a>
            </li>
        `;
    }
}

// 添加管理员面板（新增 - 在仪表盘顶部显示管理员入口按钮）
function addAdminPanel() {
    const mainContent = document.getElementById('mainContent');

    // 在页面顶部添加管理员快捷入口
    const adminButton = document.createElement('div');
    adminButton.className = 'row mb-4 fade-in';
    adminButton.innerHTML = `
        <div class="col-12">
            <div class="card bg-primary text-white">
                <div class="card-body d-flex justify-content-between align-items-center">
                    <div>
                        <h5 class="card-title mb-1"><i class="fas fa-user-shield me-2"></i>管理员面板</h5>
                        <p class="card-text mb-0 small">管理图书、查看系统统计</p>
                    </div>
                    <button class="btn btn-light" onclick="showAdminPanel()">
                        <i class="fas fa-cog me-1"></i>进入管理面板
                    </button>
                </div>
            </div>
        </div>
    `;

    // 将管理员按钮插入到现有内容之前
    const existingContent = mainContent.firstChild;
    if (existingContent) {
        mainContent.insertBefore(adminButton, existingContent);
    } else {
        mainContent.appendChild(adminButton);
    }
}

// 显示登录页面（添加提示）
function showLogin() {
    const mainContent = document.getElementById('mainContent');
    mainContent.innerHTML = `
        <div class="row justify-content-center fade-in">
            <div class="col-md-6 col-lg-5">
                <div class="card shadow">
                    <div class="card-header bg-primary text-white text-center">
                        <h4 class="mb-0"><i class="fas fa-sign-in-alt me-2"></i>用户登录</h4>
                    </div>
                    <div class="card-body p-4">
                        <form id="loginForm">
                            <div class="mb-3">
                                <label for="email" class="form-label">邮箱地址 <span class="text-danger">*</span></label>
                                <input type="email" class="form-control" id="email" required>
                            </div>
                            <div class="mb-3">
                                <label for="password" class="form-label">密码 <span class="text-muted">(二选一)</span></label>
                                <input type="password" class="form-control" id="password" placeholder="输入密码登录">
                            </div>
                            <div class="mb-3">
                                <label for="captcha" class="form-label">验证码 <span class="text-muted">(二选一)</span></label>
                                <div class="input-group">
                                    <input type="text" class="form-control" id="captcha" placeholder="输入验证码登录">
                                    <button type="button" class="btn btn-outline-primary" onclick="sendCaptcha('login')">
                                        发送验证码
                                    </button>
                                </div>
                            </div>
                            <button type="submit" class="btn btn-primary w-100">
                                <i class="fas fa-sign-in-alt me-1"></i>登录
                            </button>
                        </form>
                        <hr>
                        <div class="text-center">
                            <a href="#" onclick="showRegister()">还没有账号？立即注册</a>
                        </div>
                        <div class="text-center mt-2">
                            <small class="text-muted">
                                <i class="fas fa-shield-alt me-1"></i>管理员登录后自动获取管理权限
                            </small>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    `;

    document.getElementById('loginForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await login();
    });
}

// 登录函数（更新版）
async function login() {
    const email = document.getElementById('email').value;
    const password = document.getElementById('password').value;
    const captcha = document.getElementById('captcha').value;

    if (!email) {
        showMessage('请输入邮箱地址', 'warning');
        return;
    }

    const requestBody = { email: email };

    // 根据用户输入决定使用密码登录还是验证码登录
    if (password && password.trim() !== '') {
        requestBody.password = password.trim();
    } else if (captcha && captcha.trim() !== '') {
        requestBody.captcha = captcha.trim();
    } else {
        showMessage('请输入密码或验证码', 'warning');
        return;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/user/login`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(requestBody)
        });

        if (response.ok) {
            const data = await response.json();
            Cookies.set('auth_token', data.token, { expires: 7 });

            // 获取用户信息并检查管理员权限
            currentUser = await getUserInfo(data.token);

            updateNavbar();
            showDashboard();

            const adminMsg = currentUser.is_admin ? ' (管理员)' : '';
            showMessage('登录成功！' + adminMsg, 'success');
        } else {
            const error = await response.text();
            showMessage('登录失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 检查自动登录（更新版）
async function checkAutoLogin() {
    const token = Cookies.get('auth_token');
    if (token) {
        try {
            // 验证token有效性并获取用户信息
            currentUser = await getUserInfo(token);
            showDashboard();
        } catch (error) {
            // token无效，清除cookie
            Cookies.remove('auth_token');
            showLogin();
        }
    } else {
        showLogin();
    }
}

// 刷新令牌后重新获取用户信息
async function refreshToken() {
    const token = Cookies.get('auth_token');
    if (!token) return null;

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/user/refresh`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (response.ok) {
            const data = await response.json();
            Cookies.set('auth_token', data.token, { expires: 7 });
            // 刷新后重新获取用户信息和管理员状态
            currentUser = await getUserInfo(data.token);
            updateNavbar();
            return data.token;
        } else {
            return null;
        }
    } catch (error) {
        console.error('刷新令牌失败:', error);
        return null;
    } finally {
        hideLoading();
    }
}

// 显示注册页面 - 手机号为可选
function showRegister() {
    const mainContent = document.getElementById('mainContent');
    mainContent.innerHTML = `
        <div class="row justify-content-center fade-in">
            <div class="col-md-6 col-lg-5">
                <div class="card shadow">
                    <div class="card-header bg-primary text-white text-center">
                        <h4 class="mb-0"><i class="fas fa-user-plus me-2"></i>用户注册</h4>
                    </div>
                    <div class="card-body p-4">
                        <form id="registerForm">
                            <div class="mb-3">
                                <label for="regUsername" class="form-label">用户名 <span class="text-danger">*</span></label>
                                <input type="text" class="form-control" id="regUsername" required>
                            </div>
                            <div class="mb-3">
                                <label for="regEmail" class="form-label">邮箱 <span class="text-danger">*</span></label>
                                <input type="email" class="form-control" id="regEmail" required>
                            </div>
                            <div class="mb-3">
                                <label for="regPassword" class="form-label">密码 <span class="text-danger">*</span></label>
                                <input type="password" class="form-control" id="regPassword" required>
                            </div>
                            <div class="mb-3">
                                <label for="regPhone" class="form-label">手机号 <span class="text-muted">(选填)</span></label>
                                <input type="tel" class="form-control" id="regPhone" placeholder="选填">
                            </div>
                            <div class="mb-3">
                                <label for="regCaptcha" class="form-label">验证码 <span class="text-danger">*</span></label>
                                <div class="input-group">
                                    <input type="text" class="form-control" id="regCaptcha" placeholder="4位验证码" required>
                                    <button type="button" class="btn btn-outline-primary" onclick="sendCaptcha('register')">
                                        发送验证码
                                    </button>
                                </div>
                            </div>
                            <button type="submit" class="btn btn-primary w-100">
                                <i class="fas fa-user-plus me-1"></i>注册
                            </button>
                        </form>
                        <hr>
                        <div class="text-center">
                            <a href="#" onclick="showLogin()">已有账号？立即登录</a>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    `;

    document.getElementById('registerForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await register();
    });
}

// 注册 - 手机号可选，不填写时不传或传null
async function register() {
    const username = document.getElementById('regUsername').value;
    const email = document.getElementById('regEmail').value;
    const password = document.getElementById('regPassword').value;
    const phone = document.getElementById('regPhone').value;
    const captcha = document.getElementById('regCaptcha').value;

    if (!username || !email || !password || !captcha) {
        showMessage('请填写所有必填字段', 'warning');
        return;
    }

    // 构建请求体，phone为空时不传该字段
    const requestBody = {
        username: username,
        email: email,
        password: password,
        captcha: captcha
    };

    if (phone && phone.trim() !== '') {
        requestBody.phone = phone.trim();
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/user/register`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(requestBody)
        });

        if (response.ok) {
            showMessage('注册成功！请登录', 'success');
            showLogin();
        } else {
            const error = await response.text();
            showMessage('注册失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 验证码类型常量
const CaptchaType = {
    UNKNOWN: 0,
    REGISTER: 1,
    LOGIN: 2,
    RESET_PASSWORD: 3,
    CHANGE_EMAIL: 4,
    CHANGE_PHONE: 5,
    AUTH: 6,
    RESERVATION_PROTOCOL_FIRST: 7,
    RESERVATION_PROTOCOL_SECOND: 8,
    RESERVATION_PROTOCOL_THIRD: 9,
    RESERVATION_PROTOCOL_FOURTH: 10,
    RESERVATION_PROTOCOL_FIFTH: 11,
    RESERVATION_PROTOCOL_SIXTH: 12,
    RESERVATION_PROTOCOL_SEVENTH: 13,
    RESERVATION_PROTOCOL_EIGHTH: 14
};

// 发送验证码（只保留需要的类型）
async function sendCaptcha(type) {
    let email;
    let captchaType;

    switch (type) {
        case 'register':
            email = document.getElementById('regEmail')?.value;
            captchaType = CaptchaType.REGISTER;
            break;
        case 'login':
            email = document.getElementById('email')?.value;
            captchaType = CaptchaType.LOGIN;
            break;
        case 'password':
            email = document.getElementById('pwdEmail')?.value;
            captchaType = CaptchaType.RESET_PASSWORD;
            break;
        default:
            captchaType = CaptchaType.UNKNOWN;
    }

    if (!email) {
        showMessage('请先输入邮箱地址', 'warning');
        return false;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/captcha/email`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ email, type: captchaType })
        });

        if (response.ok) {
            showMessage('验证码已发送到您的邮箱', 'success');
            return true;
        } else {
            const error = await response.text();
            showMessage('发送验证码失败：' + error, 'error');
            return false;
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
        return false;
    } finally {
        hideLoading();
    }
}

// 退出登录
function logout() {
    Cookies.remove('auth_token');
    currentUser = null;
    updateNavbar();
    showLogin();
    showMessage('已退出登录', 'success');
}

// HTML转义
function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// 显示用户信息 - 手机号可以为空
async function showUserInfo() {
    if (!currentUser) return;

    const mainContent = document.getElementById('mainContent');
    mainContent.innerHTML = `
        <div class="row justify-content-center fade-in">
            <div class="col-md-8">
                <div class="card">
                    <div class="card-header bg-primary text-white">
                        <h5 class="mb-0"><i class="fas fa-id-card me-2"></i>个人信息</h5>
                    </div>
                    <div class="card-body">
                        <form id="userInfoForm">
                            <div class="mb-3">
                                <label class="form-label">用户名</label>
                                <input type="text" class="form-control" value="${escapeHtml(currentUser.username)}" disabled>
                            </div>
                            <div class="mb-3">
                                <label class="form-label">邮箱</label>
                                <input type="email" class="form-control" value="${escapeHtml(currentUser.email)}" disabled>
                            </div>
                            <div class="mb-3">
                                <label for="phone" class="form-label">手机号</label>
                                <input type="tel" class="form-control" id="phone" value="${escapeHtml(currentUser.phone || '')}" placeholder="选填">
                                <small class="text-muted">手机号可选，不填写则为空</small>
                            </div>
                            <div class="mb-3">
                                <label class="form-label">最大借书数量</label>
                                <input type="text" class="form-control" value="${currentUser.max_borrow || 5}" disabled>
                            </div>
                            <div class="mb-3">
                                <label class="form-label">当前借书数量</label>
                                <input type="text" class="form-control" value="${currentUser.borrow_count || 0}" disabled>
                            </div>
                            <div class="mb-3">
                                <label class="form-label">上次登录时间</label>
                                <input type="text" class="form-control" value="${currentUser.last_login_at ? new Date(currentUser.last_login_at * 1000).toLocaleString() : '-'}" disabled>
                            </div>
                            <button type="button" class="btn btn-primary" onclick="updateUserInfo()">
                                <i class="fas fa-save me-1"></i>更新信息
                            </button>
                            <button type="button" class="btn btn-outline-danger ms-2" onclick="showChangePassword()">
                                <i class="fas fa-key me-1"></i>修改密码
                            </button>
                            <button type="button" class="btn btn-outline-danger ms-2" onclick="deleteAccount()">
                                <i class="fas fa-trash me-1"></i>删除账户
                            </button>
                        </form>
                    </div>
                </div>
            </div>
        </div>
    `;
}

// 更新用户信息 - phone可选
async function updateUserInfo() {
    const phone = document.getElementById('phone').value;
    const token = Cookies.get('auth_token');

    // 只有填写了手机号才传递
    const requestBody = {};
    if (phone && phone.trim() !== '') {
        requestBody.phone = phone.trim();
    } else {
        // 如果用户清空了手机号，传递null表示清空
        requestBody.phone = null;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/user/update`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            },
            body: JSON.stringify(requestBody)
        });

        if (response.ok) {
            // 刷新用户信息
            currentUser = await getUserInfo(token);
            showMessage('个人信息更新成功', 'success');
            showUserInfo();
        } else {
            const error = await response.text();
            showMessage('更新失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 显示修改密码界面（更新版）
function showChangePassword() {
    const mainContent = document.getElementById('mainContent');
    mainContent.innerHTML = `
        <div class="row justify-content-center fade-in">
            <div class="col-md-6">
                <div class="card">
                    <div class="card-header bg-primary text-white">
                        <h5 class="mb-0"><i class="fas fa-key me-2"></i>修改密码</h5>
                    </div>
                    <div class="card-body">
                        <form id="changePwdForm">
                            <div class="mb-3">
                                <label for="pwdEmail" class="form-label">邮箱地址</label>
                                <input type="email" class="form-control" id="pwdEmail" value="${escapeHtml(currentUser?.email || '')}" ${currentUser?.email ? 'readonly' : 'required'}>
                                ${!currentUser?.email ? '<small class="text-muted">请输入注册时使用的邮箱</small>' : ''}
                            </div>
                            <div class="mb-3">
                                <label for="oldPassword" class="form-label">旧密码</label>
                                <input type="password" class="form-control" id="oldPassword" required>
                            </div>
                            <div class="mb-3">
                                <label for="newPassword" class="form-label">新密码</label>
                                <input type="password" class="form-control" id="newPassword" required>
                            </div>
                            <div class="mb-3">
                                <label for="pwdCaptcha" class="form-label">验证码</label>
                                <div class="input-group">
                                    <input type="text" class="form-control" id="pwdCaptcha" placeholder="请输入4位验证码" required>
                                    <button type="button" class="btn btn-outline-primary" onclick="sendCaptchaForPassword()">
                                        发送验证码
                                    </button>
                                </div>
                            </div>
                            <button type="submit" class="btn btn-primary w-100">确认修改</button>
                            <button type="button" class="btn btn-secondary w-100 mt-2" onclick="showUserInfo()">返回</button>
                        </form>
                    </div>
                </div>
            </div>
        </div>
    `;

    document.getElementById('changePwdForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await changePassword();
    });
}

// 发送修改密码验证码（更新版）
async function sendCaptchaForPassword() {
    const email = document.getElementById('pwdEmail')?.value;
    if (!email) {
        showMessage('请填写邮箱地址', 'warning');
        return;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/captcha/email`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                email: email,
                type: CaptchaType.RESET_PASSWORD
            })
        });

        if (response.ok) {
            showMessage('验证码已发送到您的邮箱', 'success');
        } else {
            const error = await response.text();
            showMessage('发送验证码失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 修改密码（更新版）
async function changePassword() {
    const oldPassword = document.getElementById('oldPassword').value;
    const newPassword = document.getElementById('newPassword').value;
    const captcha = document.getElementById('pwdCaptcha').value;
    const token = Cookies.get('auth_token');

    if (!oldPassword || !newPassword || !captcha) {
        showMessage('请填写所有必填字段', 'warning');
        return;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/user/password`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            },
            body: JSON.stringify({
                old_password: oldPassword,
                new_password: newPassword,
                captcha: captcha
            })
        });

        if (response.ok) {
            showMessage('密码修改成功，请重新登录', 'success');
            logout();
        } else {
            const error = await response.text();
            showMessage('修改失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 删除账户
async function deleteAccount() {
    if (!confirm('确定要删除账户吗？此操作不可恢复！')) return;

    const token = Cookies.get('auth_token');
    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/user/delete`, {
            method: 'DELETE',
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (response.ok) {
            showMessage('账户已删除', 'success');
            logout();
        } else {
            const error = await response.text();
            showMessage('删除失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}




// 显示图书详情
async function showBookDetail(isbn) {
    // 由于用户API没有单独的图书查询接口，这里展示借阅对话框
    if (currentUser) {
        if (confirm('是否借阅这本图书？')) {
            await borrowBook(isbn);
        }
    } else {
        showMessage('请先登录后借阅', 'warning');
        showLogin();
    }
}



// 显示管理员面板
async function showAdminPanel() {
    if (!currentUser || !currentUser.is_admin) {
        showMessage('无权限访问', 'error');
        return;
    }

    const mainContent = document.getElementById('mainContent');
    mainContent.innerHTML = `
        <div class="fade-in">
            <div class="row">
                <div class="col-md-3">
                    <div class="sidebar">
                        <div class="nav flex-column nav-pills" id="adminTabs">
                            <a class="nav-link active" href="#" onclick="showAdminBooks(event)">
                                <i class="fas fa-book"></i>图书管理
                            </a>
                            <a class="nav-link" href="#" onclick="showAddBookForm(event)">
                                <i class="fas fa-plus-circle"></i>添加图书
                            </a>
                        </div>
                    </div>
                </div>
                <div class="col-md-9">
                    <div id="adminContent">
                        <!-- 管理员内容将在这里显示 -->
                    </div>
                </div>
            </div>
        </div>
    `;

    // 默认显示图书列表
    showAdminBooks();
}

// 显示管理员图书列表
async function showAdminBooks(e) {
    if (e) {
        e.preventDefault();
        updateAdminTabActive(e.target);
    }

    const adminContent = document.getElementById('adminContent');
    let page = 1;
    let size = 20;
    const token = Cookies.get('auth_token');

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/admin/book/list?page=${page}&size=${size}`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (response.ok) {
            const books = await response.json();
            adminContent.innerHTML = `
                <div class="card">
                    <div class="card-header bg-primary text-white">
                        <h5 class="mb-0"><i class="fas fa-list me-2"></i>图书列表</h5>
                    </div>
                    <div class="card-body">
                        <div class="table-responsive">
                            <table class="table table-hover">
                                <thead>
                                    <tr>
                                        <th>ID</th>
                                        <th>书名</th>
                                        <th>作者</th>
                                        <th>ISBN</th>
                                        <th>分类</th>
                                        <th>总副本</th>
                                        <th>可借</th>
                                        <th>操作</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    ${books.map(book => `
                                        <tr>
                                            <td>${book.id}</td>
                                            <td>${escapeHtml(book.title)}</td>
                                            <td>${escapeHtml(book.author)}</td>
                                            <td>${book.isbn}</td>
                                            <td>${escapeHtml(book.category)}</td>
                                            <td>${book.total_copies}</td>
                                            <td>${book.available_copies}</td>
                                            <td>
                                                <button class="btn btn-sm btn-info me-1" onclick="editBook(${book.id})">编辑</button>
                                                <button class="btn btn-sm btn-danger" onclick="deleteBook(${book.id})">删除</button>
                                            </td>
                                        </tr>
                                    `).join('')}
                                </tbody>
                            </table>
                        </div>
                    </div>
                </div>
            `;
        } else {
            showMessage('获取图书列表失败', 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 显示添加图书表单
function showAddBookForm(e) {
    if (e) {
        e.preventDefault();
        updateAdminTabActive(e.target);
    }

    const adminContent = document.getElementById('adminContent');
    adminContent.innerHTML = `
        <div class="card">
            <div class="card-header bg-primary text-white">
                <h5 class="mb-0"><i class="fas fa-plus-circle me-2"></i>添加图书</h5>
            </div>
            <div class="card-body">
                <form id="addBookForm">
                    <div class="mb-3">
                        <label for="title" class="form-label">书名 *</label>
                        <input type="text" class="form-control" id="title" required>
                    </div>
                    <div class="mb-3">
                        <label for="author" class="form-label">作者 *</label>
                        <input type="text" class="form-control" id="author" required>
                    </div>
                    <div class="mb-3">
                        <label for="isbn" class="form-label">ISBN *</label>
                        <input type="text" class="form-control" id="isbn" required>
                    </div>
                    <div class="mb-3">
                        <label for="category" class="form-label">分类 *</label>
                        <input type="text" class="form-control" id="category" required>
                    </div>
                    <div class="mb-3">
                        <label for="totalCopies" class="form-label">总副本数 *</label>
                        <input type="number" class="form-control" id="totalCopies" required min="1">
                    </div>
                    <div class="mb-3">
                        <label for="availableCopies" class="form-label">可借副本数 *</label>
                        <input type="number" class="form-control" id="availableCopies" required min="0">
                    </div>
                    <button type="submit" class="btn btn-primary">添加图书</button>
                </form>
            </div>
        </div>
    `;

    document.getElementById('addBookForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await addBook();
    });
}

// 添加图书
async function addBook() {
    const title = document.getElementById('title').value;
    const author = document.getElementById('author').value;
    const isbn = document.getElementById('isbn').value;
    const category = document.getElementById('category').value;
    const total_copies = parseInt(document.getElementById('totalCopies').value);
    const available_copies = parseInt(document.getElementById('availableCopies').value);
    const token = Cookies.get('auth_token');

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/admin/book/add`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            },
            body: JSON.stringify({ title, author, isbn, category, total_copies, available_copies })
        });

        if (response.ok) {
            showMessage('图书添加成功', 'success');
            showAdminBooks();
        } else {
            const error = await response.text();
            showMessage('添加失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 编辑图书
async function editBook(bookId) {
    const token = Cookies.get('auth_token');
    showLoading();

    try {
        const response = await fetch(`${backendUrl}/admin/book/info?book_id=${bookId}`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (response.ok) {
            const book = await response.json();
            const adminContent = document.getElementById('adminContent');
            adminContent.innerHTML = `
                <div class="card">
                    <div class="card-header bg-primary text-white">
                        <h5 class="mb-0"><i class="fas fa-edit me-2"></i>编辑图书</h5>
                    </div>
                    <div class="card-body">
                        <form id="editBookForm">
                            <input type="hidden" id="editBookId" value="${bookId}">
                            <div class="mb-3">
                                <label for="editTitle" class="form-label">书名</label>
                                <input type="text" class="form-control" id="editTitle" value="${escapeHtml(book.title)}">
                            </div>
                            <div class="mb-3">
                                <label for="editAuthor" class="form-label">作者</label>
                                <input type="text" class="form-control" id="editAuthor" value="${escapeHtml(book.author)}">
                            </div>
                            <div class="mb-3">
                                <label for="editIsbn" class="form-label">ISBN</label>
                                <input type="text" class="form-control" id="editIsbn" value="${book.isbn}">
                            </div>
                            <div class="mb-3">
                                <label for="editCategory" class="form-label">分类</label>
                                <input type="text" class="form-control" id="editCategory" value="${escapeHtml(book.category)}">
                            </div>
                            <div class="mb-3">
                                <label for="editTotalCopies" class="form-label">总副本数</label>
                                <input type="number" class="form-control" id="editTotalCopies" value="${book.total_copies}">
                            </div>
                            <div class="mb-3">
                                <label for="editAvailableCopies" class="form-label">可借副本数</label>
                                <input type="number" class="form-control" id="editAvailableCopies" value="${book.available_copies}">
                            </div>
                            <button type="submit" class="btn btn-primary">保存修改</button>
                            <button type="button" class="btn btn-secondary" onclick="showAdminBooks()">取消</button>
                        </form>
                    </div>
                </div>
            `;

            document.getElementById('editBookForm').addEventListener('submit', async (e) => {
                e.preventDefault();
                await updateBook(bookId);
            });
        } else {
            showMessage('获取图书信息失败', 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 更新图书 - 所有字段都是可选的，只传递有值的字段
async function updateBook(bookId) {
    const title = document.getElementById('editTitle').value;
    const author = document.getElementById('editAuthor').value;
    const isbn = document.getElementById('editIsbn').value;
    const category = document.getElementById('editCategory').value;
    const total_copies = document.getElementById('editTotalCopies').value;
    const available_copies = document.getElementById('editAvailableCopies').value;
    const token = Cookies.get('auth_token');

    const requestBody = { book_id: bookId };

    // 只传递用户填写了的字段
    if (title && title.trim() !== '') {
        requestBody.title = title.trim();
    }
    if (author && author.trim() !== '') {
        requestBody.author = author.trim();
    }
    if (isbn && isbn.trim() !== '') {
        requestBody.isbn = isbn.trim();
    }
    if (category && category.trim() !== '') {
        requestBody.category = category.trim();
    }
    if (total_copies && !isNaN(parseInt(total_copies))) {
        requestBody.total_copies = parseInt(total_copies);
    }
    if (available_copies && !isNaN(parseInt(available_copies))) {
        requestBody.available_copies = parseInt(available_copies);
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/admin/book/update`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            },
            body: JSON.stringify(requestBody)
        });

        if (response.ok) {
            showMessage('图书更新成功', 'success');
            showAdminBooks();
        } else {
            const error = await response.text();
            showMessage('更新失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 删除图书
async function deleteBook(bookId) {
    if (!confirm('确定要删除这本图书吗？')) return;

    const token = Cookies.get('auth_token');
    showLoading();
    try {
        const response = await fetch(`${backendUrl}/admin/book/delete?book_id=${bookId}`, {
            method: 'DELETE',
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (response.ok) {
            showMessage('图书删除成功', 'success');
            showAdminBooks();
        } else {
            const error = await response.text();
            showMessage('删除失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 更新管理员选项卡活跃状态
function updateAdminTabActive(target) {
    const allTabs = document.querySelectorAll('#adminTabs .nav-link');
    allTabs.forEach(tab => tab.classList.remove('active'));
    target.classList.add('active');
}

// 借阅图书
async function borrowBook(isbn) {
    const token = Cookies.get('auth_token');
    if (!token) {
        showMessage('请先登录', 'warning');
        showLogin();
        return;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/book/borrow`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            },
            body: JSON.stringify({ isbn: isbn })
        });

        if (response.ok) {
            showMessage('借阅成功！请在借阅历史中查看', 'success');
            // 刷新仪表盘以更新借阅数量
            if (currentUser) {
                currentUser = await getUserInfo(token);
            }
            showDashboard();
        } else {
            const error = await response.text();
            showMessage('借阅失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 续借图书
async function renewBook(isbn) {
    const token = Cookies.get('auth_token');
    if (!token) {
        showMessage('请先登录', 'warning');
        showLogin();
        return;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/book/renew`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            },
            body: JSON.stringify({ isbn: isbn })
        });

        if (response.ok) {
            showMessage('续借成功！到期时间已延长一个月', 'success');
            // 刷新借阅历史页面
            showBorrowHistory();
        } else {
            const error = await response.text();
            showMessage('续借失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 归还图书
async function returnBook(isbn) {
    const token = Cookies.get('auth_token');
    if (!token) {
        showMessage('请先登录', 'warning');
        showLogin();
        return;
    }

    if (!confirm('确定要归还这本图书吗？')) {
        return;
    }

    showLoading();
    try {
        const response = await fetch(`${backendUrl}/api/book/return`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            },
            body: JSON.stringify({ isbn: isbn })
        });

        if (response.ok) {
            showMessage('归还成功！', 'success');
            // 刷新用户信息和借阅历史
            if (currentUser) {
                currentUser = await getUserInfo(token);
            }
            showBorrowHistory();
        } else {
            const error = await response.text();
            showMessage('归还失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 获取借阅历史
async function getBorrowHistory() {
    const token = Cookies.get('auth_token');
    if (!token) {
        showMessage('请先登录', 'warning');
        showLogin();
        return null;
    }

    try {
        const response = await fetch(`${backendUrl}/api/book/history`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (response.ok) {
            return await response.json();
        } else {
            const error = await response.text();
            showMessage('获取借阅历史失败：' + error, 'error');
            return null;
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
        return null;
    }
}

// 更新 showBorrowHistory 函数，添加快捷操作按钮
async function showBorrowHistory() {
    const token = Cookies.get('auth_token');
    if (!token) {
        showMessage('请先登录', 'warning');
        showLogin();
        return;
    }

    showLoading();

    try {
        const response = await fetch(`${backendUrl}/api/book/history`, {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });

        if (response.ok) {
            const history = await response.json();
            const mainContent = document.getElementById('mainContent');

            const currentBorrows = history.filter(record => record.return_at === 0);

            mainContent.innerHTML = `
                <div class="fade-in">
                    <div class="row mb-4">
                        <div class="col-md-6 col-lg-4 mx-auto">
                            <div class="stat-card" style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);">
                                <i class="fas fa-book-reader"></i>
                                <h3>${currentBorrows.length}</h3>
                                <p>当前借阅图书</p>
                            </div>
                        </div>
                    </div>
                    
                    <div class="row mb-4">
                        <div class="col-12">
                            <div class="card">
                                <div class="card-body">
                                    <h5 class="card-title mb-3"><i class="fas fa-tools me-2"></i>快捷操作</h5>
                                    <div class="d-flex flex-wrap gap-2">
                                        <button class="btn btn-primary" onclick="showBorrowDialog()">
                                            <i class="fas fa-book me-1"></i>借书
                                        </button>
                                        <button class="btn btn-warning" onclick="showRenewDialog()">
                                            <i class="fas fa-sync-alt me-1"></i>续借
                                        </button>
                                        <button class="btn btn-success" onclick="showReturnDialog()">
                                            <i class="fas fa-undo-alt me-1"></i>还书
                                        </button>
                                        <button class="btn btn-info" onclick="showDashboard()">
                                            <i class="fas fa-home me-1"></i>返回首页
                                        </button>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                    
                    <div class="card">
                        <div class="card-header bg-primary text-white">
                            <h5 class="mb-0"><i class="fas fa-history me-2"></i>我的借阅历史</h5>
                        </div>
                        <div class="card-body">
                            ${history.length === 0 ? `
                                <div class="text-center py-5">
                                    <i class="fas fa-book-open fa-3x text-muted mb-3"></i>
                                    <p class="text-muted">暂无借阅记录</p>
                                    <button class="btn btn-primary" onclick="showBorrowDialog()">去借书</button>
                                </div>
                            ` : `
                                <div class="table-responsive">
                                    <table class="table table-hover">
                                        <thead>
                                            <tr>
                                                <th>书名</th>
                                                <th>作者</th>
                                                <th>ISBN</th>
                                                <th>分类</th>
                                                <th>借阅时间</th>
                                                <th>应还时间</th>
                                                <th>状态</th>
                                                <th>续借次数</th>
                                                <th>操作</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            ${history.map(record => {
                const now = Math.floor(Date.now() / 1000);
                const isOverdue = record.return_at === 0 && record.due_at < now;
                const status = record.return_at !== 0 ? '已归还' : (isOverdue ? '逾期未还' : '借阅中');
                let statusClass = '';
                if (status === '已归还') statusClass = 'text-success';
                else if (status === '逾期未还') statusClass = 'text-danger fw-bold';
                else statusClass = 'text-primary';

                return `
                                                    <tr>
                                                        <td><strong>${escapeHtml(record.title)}</strong></td>
                                                        <td>${escapeHtml(record.author)}</td>
                                                        <td><code>${record.isbn}</code></td>
                                                        <td><span class="badge bg-secondary">${escapeHtml(record.category)}</span></td>
                                                        <td>${new Date(record.borrow_at * 1000).toLocaleString()}</td>
                                                        <td class="${isOverdue ? 'text-danger fw-bold' : ''}">
                                                            ${new Date(record.due_at * 1000).toLocaleString()}
                                                            ${isOverdue ? ' <i class="fas fa-exclamation-triangle"></i>' : ''}
                                                        </td>
                                                        <td class="${statusClass}">${status}</td>
                                                        <td>${record.renew_count}</td>
                                                        <td>
                                                            ${record.return_at === 0 ? `
                                                                <button class="btn btn-sm btn-warning me-1" onclick="renewBook('${record.isbn}')" title="续借">
                                                                    <i class="fas fa-sync-alt"></i>
                                                                </button>
                                                                <button class="btn btn-sm btn-success" onclick="returnBook('${record.isbn}')" title="归还">
                                                                    <i class="fas fa-undo-alt"></i>
                                                                </button>
                                                            ` : `
                                                                <span class="text-muted">-</span>
                                                            `}
                                                        </td>
                                                    </tr>
                                                `;
            }).join('')}
                                        </tbody>
                                    </table>
                                </div>
                            `}
                        </div>
                    </div>
                </div>
            `;
        } else {
            const error = await response.text();
            showMessage('获取借阅历史失败：' + error, 'error');
        }
    } catch (error) {
        showMessage('网络错误：' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// 显示图书详情和借阅确认对话框
async function showBookDetail(isbn, title) {
    if (!currentUser) {
        showMessage('请先登录后借阅', 'warning');
        showLogin();
        return;
    }

    // 创建自定义确认对话框
    const modalHtml = `
        <div class="modal fade" id="borrowConfirmModal" tabindex="-1">
            <div class="modal-dialog">
                <div class="modal-content">
                    <div class="modal-header bg-primary text-white">
                        <h5 class="modal-title"><i class="fas fa-book me-2"></i>确认借阅</h5>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal"></button>
                    </div>
                    <div class="modal-body">
                        <p>确定要借阅《<strong>${escapeHtml(title || '这本图书')}</strong>》吗？</p>
                        <p class="text-muted small">请确认您还有借阅额度，且图书有可借副本。</p>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">取消</button>
                        <button type="button" class="btn btn-primary" id="confirmBorrowBtn">确认借阅</button>
                    </div>
                </div>
            </div>
        </div>
    `;

    // 移除已存在的模态框
    const existingModal = document.getElementById('borrowConfirmModal');
    if (existingModal) {
        existingModal.remove();
    }

    document.body.insertAdjacentHTML('beforeend', modalHtml);
    const modal = new bootstrap.Modal(document.getElementById('borrowConfirmModal'));

    document.getElementById('confirmBorrowBtn').onclick = async () => {
        modal.hide();
        await borrowBook(isbn);
    };

    modal.show();
}

// 更新热门图书卡片，添加点击借阅功能
// 更新 showDashboard 函数，添加快速操作按钮
async function showDashboard() {
    const mainContent = document.getElementById('mainContent');

    // 获取热门图书
    let hotBooks = [];
    try {
        const response = await fetch(`${backendUrl}/api/statistics/hot`);
        if (response.ok) {
            hotBooks = await response.json();
        }
    } catch (error) {
        console.error('获取热门图书失败:', error);
    }

    let userStatsHtml = '';
    if (currentUser) {
        userStatsHtml = `
            <div class="row mb-4">
                <div class="col-md-4">
                    <div class="stat-card">
                        <i class="fas fa-book"></i>
                        <h3>${currentUser.borrow_count || 0}</h3>
                        <p>当前借阅</p>
                    </div>
                </div>
                <div class="col-md-4">
                    <div class="stat-card" style="background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);">
                        <i class="fas fa-ticket-alt"></i>
                        <h3>${currentUser.max_borrow || 5}</h3>
                        <p>最大借阅量</p>
                    </div>
                </div>
                <div class="col-md-4">
                    <div class="stat-card" style="background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);">
                        <i class="fas fa-clock"></i>
                        <h3>${currentUser.last_login_at ? new Date(currentUser.last_login_at * 1000).toLocaleDateString() : '-'}</h3>
                        <p>上次登录</p>
                    </div>
                </div>
            </div>
        `;
    }

    mainContent.innerHTML = `
        <div class="fade-in">
            ${userStatsHtml}
            
            ${currentUser ? `
                <div class="row mb-4">
                    <div class="col-12">
                        <div class="card">
                            <div class="card-body">
                                <h5 class="card-title mb-3"><i class="fas fa-tools me-2"></i>快捷操作</h5>
                                <div class="d-flex flex-wrap gap-2">
                                    <button class="btn btn-primary" onclick="showBorrowDialog()">
                                        <i class="fas fa-book me-1"></i>借书
                                    </button>
                                    <button class="btn btn-warning" onclick="showRenewDialog()">
                                        <i class="fas fa-sync-alt me-1"></i>续借
                                    </button>
                                    <button class="btn btn-success" onclick="showReturnDialog()">
                                        <i class="fas fa-undo-alt me-1"></i>还书
                                    </button>
                                    <button class="btn btn-info" onclick="showBorrowHistory()">
                                        <i class="fas fa-history me-1"></i>借阅记录
                                    </button>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            ` : ''}
            
            <div class="row mb-4">
                <div class="col-12">
                    <div class="d-flex justify-content-between align-items-center">
                        <h5><i class="fas fa-fire text-danger me-2"></i>热门图书排行榜</h5>
                        <span class="text-muted small">点击图书可直接借阅</span>
                    </div>
                </div>
            </div>
            
            <div class="row">
                ${hotBooks.map((book, index) => `
                    <div class="col-md-3 col-sm-6 mb-3">
                        <div class="card book-card h-100" onclick="showBookDetail('${book.isbn}', '${escapeHtml(book.title).replace(/'/g, "\\'")}')">
                            <div class="card-img-top text-center pt-4">
                                <i class="fas fa-book fa-3x text-primary"></i>
                            </div>
                            <div class="card-body">
                                <h6 class="card-title">${escapeHtml(book.title)}</h6>
                                <p class="card-text small text-muted">作者：${escapeHtml(book.author)}</p>
                                <p class="card-text small text-muted">分类：${escapeHtml(book.category)}</p>
                                <p class="card-text small text-muted">ISBN：${book.isbn}</p>
                                <div class="d-flex justify-content-between align-items-center mt-2">
                                    <span class="badge bg-primary">借阅 ${book.borrow_count}次</span>
                                    <span class="badge ${book.available_copies > 0 ? 'bg-success' : 'bg-danger'}">
                                        ${book.available_copies > 0 ? `剩余 ${book.available_copies}册` : '无库存'}
                                    </span>
                                </div>
                                ${index < 3 ? '<div class="position-absolute top-0 start-0 m-2"><span class="badge bg-warning">Top ' + (index + 1) + '</span></div>' : ''}
                            </div>
                        </div>
                    </div>
                `).join('')}
            </div>
            
            ${hotBooks.length === 0 ? `
                <div class="text-center py-5">
                    <i class="fas fa-book-open fa-3x text-muted mb-3"></i>
                    <p class="text-muted">暂无图书数据</p>
                </div>
            ` : ''}
        </div>
    `;

    // 如果是管理员，显示管理员面板
    if (currentUser && currentUser.is_admin) {
        addAdminPanel();
    }
}

// 在借阅历史页面刷新当前借阅数量的函数
async function refreshBorrowCount() {
    if (!currentUser) return;
    const token = Cookies.get('auth_token');
    try {
        const refreshedUser = await getUserInfo(token);
        currentUser.borrow_count = refreshedUser.borrow_count;
        // 更新导航栏中的显示
        updateNavbar();
    } catch (error) {
        console.error('刷新借阅数量失败:', error);
    }
}

// 显示借书对话框（支持手动输入ISBN）
function showBorrowDialog() {
    if (!currentUser) {
        showMessage('请先登录后借阅', 'warning');
        showLogin();
        return;
    }

    // 创建借书模态框
    const modalHtml = `
        <div class="modal fade" id="borrowBookModal" tabindex="-1">
            <div class="modal-dialog">
                <div class="modal-content">
                    <div class="modal-header bg-primary text-white">
                        <h5 class="modal-title"><i class="fas fa-book me-2"></i>借阅图书</h5>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal"></button>
                    </div>
                    <div class="modal-body">
                        <form id="borrowBookForm">
                            <div class="mb-3">
                                <label for="borrowIsbn" class="form-label">图书ISBN <span class="text-danger">*</span></label>
                                <input type="text" class="form-control" id="borrowIsbn" placeholder="请输入13位ISBN" maxlength="13" required>
                                <small class="text-muted">示例：9787123456789</small>
                            </div>
                            <div class="alert alert-info mt-3">
                                <i class="fas fa-info-circle me-2"></i>
                                您也可以从热门图书排行榜直接点击借阅
                            </div>
                        </form>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">取消</button>
                        <button type="button" class="btn btn-primary" id="submitBorrowBtn">确认借阅</button>
                    </div>
                </div>
            </div>
        </div>
    `;

    // 移除已存在的模态框
    const existingModal = document.getElementById('borrowBookModal');
    if (existingModal) {
        existingModal.remove();
    }

    document.body.insertAdjacentHTML('beforeend', modalHtml);
    const modal = new bootstrap.Modal(document.getElementById('borrowBookModal'));

    document.getElementById('submitBorrowBtn').onclick = async () => {
        const isbn = document.getElementById('borrowIsbn').value.trim();
        if (!isbn) {
            showMessage('请输入图书ISBN', 'warning');
            return;
        }
        if (isbn.length !== 13 || !/^\d+$/.test(isbn)) {
            showMessage('请输入有效的13位数字ISBN', 'warning');
            return;
        }
        modal.hide();
        await borrowBook(isbn);
    };

    // 支持回车提交
    document.getElementById('borrowIsbn').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            e.preventDefault();
            document.getElementById('submitBorrowBtn').click();
        }
    });

    modal.show();
}

// 显示续借对话框（支持手动输入ISBN）
function showRenewDialog() {
    if (!currentUser) {
        showMessage('请先登录', 'warning');
        showLogin();
        return;
    }

    const modalHtml = `
        <div class="modal fade" id="renewBookModal" tabindex="-1">
            <div class="modal-dialog">
                <div class="modal-content">
                    <div class="modal-header bg-warning text-dark">
                        <h5 class="modal-title"><i class="fas fa-sync-alt me-2"></i>续借图书</h5>
                        <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                    </div>
                    <div class="modal-body">
                        <form id="renewBookForm">
                            <div class="mb-3">
                                <label for="renewIsbn" class="form-label">图书ISBN <span class="text-danger">*</span></label>
                                <input type="text" class="form-control" id="renewIsbn" placeholder="请输入13位ISBN" maxlength="13" required>
                                <small class="text-muted">请输入您已借阅的图书ISBN</small>
                            </div>
                            <div class="alert alert-warning mt-3">
                                <i class="fas fa-exclamation-triangle me-2"></i>
                                续借后到期时间将延长一个月，每本书最多可续借次数由系统限制
                            </div>
                        </form>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">取消</button>
                        <button type="button" class="btn btn-warning" id="submitRenewBtn">确认续借</button>
                    </div>
                </div>
            </div>
        </div>
    `;

    const existingModal = document.getElementById('renewBookModal');
    if (existingModal) {
        existingModal.remove();
    }

    document.body.insertAdjacentHTML('beforeend', modalHtml);
    const modal = new bootstrap.Modal(document.getElementById('renewBookModal'));

    document.getElementById('submitRenewBtn').onclick = async () => {
        const isbn = document.getElementById('renewIsbn').value.trim();
        if (!isbn) {
            showMessage('请输入图书ISBN', 'warning');
            return;
        }
        if (isbn.length !== 13 || !/^\d+$/.test(isbn)) {
            showMessage('请输入有效的13位数字ISBN', 'warning');
            return;
        }
        modal.hide();
        await renewBook(isbn);
    };

    document.getElementById('renewIsbn').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            e.preventDefault();
            document.getElementById('submitRenewBtn').click();
        }
    });

    modal.show();
}

// 显示归还对话框（支持手动输入ISBN）
function showReturnDialog() {
    if (!currentUser) {
        showMessage('请先登录', 'warning');
        showLogin();
        return;
    }

    const modalHtml = `
        <div class="modal fade" id="returnBookModal" tabindex="-1">
            <div class="modal-dialog">
                <div class="modal-content">
                    <div class="modal-header bg-success text-white">
                        <h5 class="modal-title"><i class="fas fa-undo-alt me-2"></i>归还图书</h5>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal"></button>
                    </div>
                    <div class="modal-body">
                        <form id="returnBookForm">
                            <div class="mb-3">
                                <label for="returnIsbn" class="form-label">图书ISBN <span class="text-danger">*</span></label>
                                <input type="text" class="form-control" id="returnIsbn" placeholder="请输入13位ISBN" maxlength="13" required>
                                <small class="text-muted">请输入您要归还的图书ISBN</small>
                            </div>
                            <div class="alert alert-success mt-3">
                                <i class="fas fa-check-circle me-2"></i>
                                确认归还后，图书将重新上架可供其他用户借阅
                            </div>
                        </form>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">取消</button>
                        <button type="button" class="btn btn-success" id="submitReturnBtn">确认归还</button>
                    </div>
                </div>
            </div>
        </div>
    `;

    const existingModal = document.getElementById('returnBookModal');
    if (existingModal) {
        existingModal.remove();
    }

    document.body.insertAdjacentHTML('beforeend', modalHtml);
    const modal = new bootstrap.Modal(document.getElementById('returnBookModal'));

    document.getElementById('submitReturnBtn').onclick = async () => {
        const isbn = document.getElementById('returnIsbn').value.trim();
        if (!isbn) {
            showMessage('请输入图书ISBN', 'warning');
            return;
        }
        if (isbn.length !== 13 || !/^\d+$/.test(isbn)) {
            showMessage('请输入有效的13位数字ISBN', 'warning');
            return;
        }
        modal.hide();
        await returnBook(isbn);
    };

    document.getElementById('returnIsbn').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            e.preventDefault();
            document.getElementById('submitReturnBtn').click();
        }
    });

    modal.show();
}

