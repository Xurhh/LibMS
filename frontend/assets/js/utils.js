// 工具函数

// 显示消息提示
function showMessage(message, type = 'success') {
  const container = document.getElementById('message-container') || createMessageContainer();
  const messageEl = document.createElement('div');
  messageEl.className = `message message-${type}`;
  messageEl.textContent = message;
  
  container.appendChild(messageEl);
  
  setTimeout(() => {
    messageEl.remove();
  }, 3000);
}

function formatDateToRFC3339(dateStr) {
  if (!dateStr) return null;
  // 如果已经是完整格式，直接返回
  if (dateStr.includes('T')) return dateStr;
  // 将 YYYY-MM-DD 转换为 YYYY-MM-DDTHH:MM:SSZ
  return dateStr + 'T00:00:00Z';
}

// 创建消息容器
function createMessageContainer() {
  const container = document.createElement('div');
  container.id = 'message-container';
  container.style.cssText = `
    position: fixed;
    top: 20px;
    right: 20px;
    z-index: 9999;
  `;
  document.body.appendChild(container);
  return container;
}

// 显示加载状态
function showLoading() {
  let loader = document.getElementById('loader');
  if (!loader) {
    loader = document.createElement('div');
    loader.id = 'loader';
    loader.className = 'loader';
    document.body.appendChild(loader);
  }
  loader.style.display = 'flex';
}

// 隐藏加载状态
function hideLoading() {
  const loader = document.getElementById('loader');
  if (loader) {
    loader.style.display = 'none';
  }
}

// 格式化日期
function formatDate(dateStr) {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  return date.toLocaleDateString('zh-CN');
}

// 格式化时间
function formatTime(dateStr) {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  return date.toLocaleString('zh-CN');
}

// 计算天数差
function getDaysDiff(startDate, endDate) {
  const start = new Date(startDate);
  const end = new Date(endDate);
  return Math.ceil((end - start) / (1000 * 60 * 60 * 24));
}

// 验证表单
function validateForm(formElement) {
  const inputs = formElement.querySelectorAll('input[required], select[required], textarea[required]');
  let isValid = true;
  
  inputs.forEach(input => {
    if (!input.value.trim()) {
      input.classList.add('error');
      isValid = false;
    } else {
      input.classList.remove('error');
    }
  });
  
  return isValid;
}

// 清空表单
function clearForm(formElement) {
  formElement.reset();
  formElement.querySelectorAll('input, select, textarea').forEach(el => {
    el.classList.remove('error');
  });
}

// 创建分页器
function createPagination(total, current, onChange) {
  const pageSize = CONFIG.PAGE_SIZE;
  const totalPages = Math.ceil(total / pageSize);
  
  let html = '<div class="pagination">';
  
  // 上一页
  if (current > 1) {
    html += `<button onclick="this.dispatchEvent(new CustomEvent('page-change', {detail: ${current - 1}}))" class="btn btn-small">上一页</button>`;
  }
  
  // 页码
  for (let i = 1; i <= Math.min(totalPages, 5); i++) {
    if (i === current) {
      html += `<span class="page-current">${i}</span>`;
    } else {
      html += `<button onclick="this.dispatchEvent(new CustomEvent('page-change', {detail: ${i}}))" class="btn btn-small">${i}</button>`;
    }
  }
  
  if (totalPages > 5) {
    html += '<span>...</span>';
  }
  
  // 下一页
  if (current < totalPages) {
    html += `<button onclick="this.dispatchEvent(new CustomEvent('page-change', {detail: ${current + 1}}))" class="btn btn-small">下一页</button>`;
  }
  
  html += `<span class="page-info">第 ${current} / ${totalPages} 页</span>`;
  html += '</div>';
  
  return html;
}

// 创建表单输入
function createFormInput(name, label, type = 'text', required = false, options = null) {
  let html = `
    <div class="form-group">
      <label for="${name}">${label}${required ? '<span class="required">*</span>' : ''}</label>
  `;
  
  if (type === 'select') {
    html += `<select id="${name}" name="${name}" ${required ? 'required' : ''}>
      <option value="">-- 请选择 --</option>`;
    if (options) {
      options.forEach(opt => {
        html += `<option value="${opt.id}">${opt.name}</option>`;
      });
    }
    html += `</select>`;
  } else if (type === 'textarea') {
    html += `<textarea id="${name}" name="${name}" rows="4" ${required ? 'required' : ''}></textarea>`;
  } else {
    html += `<input type="${type}" id="${name}" name="${name}" ${required ? 'required' : ''} />`;
  }
  
  html += `</div>`;
  return html;
}

// 格式化金额
function formatMoney(value) {
  return parseFloat(value).toFixed(2);
}

// 获取状态标签
function getStatusBadge(status) {
  const colors = {
    borrowed: '#ff7675',
    returned: '#00b894',
    overdue: '#e17055',
    available: '#74b9ff',
    damaged: '#fdcb6e',
    lost: '#e17055',
    unpaid: '#ff7675',
    paid: '#00b894'
  };
  
  const statusText = {
    borrowed: '借阅中',
    returned: '已归还',
    overdue: '逾期',
    available: '可用',
    damaged: '损坏',
    lost: '遗失',
    unpaid: '未缴费',
    paid: '已缴费'
  };
  
  const color = colors[status] || '#95a5a6';
  const text = statusText[status] || status;
  
  return `<span class="badge" style="background-color: ${color}; color: white; padding: 4px 8px; border-radius: 3px;">${text}</span>`;
}

// 确认对话框


// 导出为CSV
function exportToCSV(data, filename) {
  if (!data || data.length === 0) {
    showMessage('没有数据可导出', 'warning');
    return;
  }
  
  const headers = Object.keys(data[0]);
  const csv = [
    headers.join(','),
    ...data.map(row => 
      headers.map(header => {
        const value = row[header];
        // 处理含有逗号的值
        if (typeof value === 'string' && value.includes(',')) {
          return `"${value}"`;
        }
        return value;
      }).join(',')
    )
  ].join('\n');
  
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
  const link = document.createElement('a');
  link.setAttribute('href', URL.createObjectURL(blob));
  link.setAttribute('download', filename || 'export.csv');
  link.style.visibility = 'hidden';
  
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}

// 深拷贝
function deepClone(obj) {
  return JSON.parse(JSON.stringify(obj));
}
