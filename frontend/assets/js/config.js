// 配置文件
const CONFIG = {
  // 后端API基础URL - 修改为你的后端服务地址
  API_BASE_URL: 'http://localhost:8080/api',
  
  // 本地存储键名
  STORAGE_KEYS: {
    TOKEN: 'library_token',
    USER: 'library_user'
  },

  // 系统常量
  // READER_TYPES: [
  //   { id: 1, name: '普通读者', maxBooks: 5, days: 30 },
  //   { id: 2, name: 'VIP读者', maxBooks: 10, days: 60 }
  // ],

  // STATUS_MAP: {
  //   borrowed: '借出中',
  //   returned: '已归还',
  //   available: '可用',
  //   damaged: '损坏',
  //   lost: '丢失'
  // },

  // FINE_TYPE: {
  //   overdue: '逾期罚款',
  //   damage: '损坏罚款'
  // },

  // FINE_STATUS: {
  //   unpaid: '未缴费',
  //   paid: '已缴费'
  // },

  // 分页配置
  PAGE_SIZE: 10,

  // 罚款规则（元/天）
  // FINE_RULE: {
  //   overduePerDay: 2.5,
  //   damageRate: 0.5  // 图书价格的50%
  // }
};

// 获取token
function getToken() {
  return localStorage.getItem(CONFIG.STORAGE_KEYS.TOKEN);
}

// 设置token
function setToken(token) {
  localStorage.setItem(CONFIG.STORAGE_KEYS.TOKEN, token);
}

// 清除token
function clearToken() {
  localStorage.removeItem(CONFIG.STORAGE_KEYS.TOKEN);
  localStorage.removeItem(CONFIG.STORAGE_KEYS.USER);
}

// 获取当前用户
function getCurrentUser() {
  const user = localStorage.getItem(CONFIG.STORAGE_KEYS.USER);
  return user ? JSON.parse(user) : null;
}

// 设置当前用户
function setCurrentUser(user) {
  localStorage.setItem(CONFIG.STORAGE_KEYS.USER, JSON.stringify(user));
}

// 检查是否已登录
function isLoggedIn() {
  return !!getToken();
}

// 检查登录状态，未登录则重定向到登录页
function checkLogin() {
  const token = getToken();
  const user = getCurrentUser();
  
  if (!token || !user) {
    // 保存当前页面路径，登录后可以跳转回来
    const currentPath = window.location.pathname;
    sessionStorage.setItem('redirectPath', currentPath);
    
    // 跳转到登录页 - 使用相对路径或绝对路径
    // 判断当前是否在 pages 子目录
    if (currentPath.includes('/pages/')) {
      window.location.href = '../index.html';
    } else {
      window.location.href = 'index.html';
    }
    return false;
  }
  return true;
}