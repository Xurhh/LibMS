// API 调用模块
class API {
    static async request(method, endpoint, data = null) {
    const token = getToken();
    const headers = { 'Content-Type': 'application/json' };
    if (token) headers['Authorization'] = `Bearer ${token}`;

    const options = { method, headers };
    if (data && (method === 'POST' || method === 'PUT')) {
      options.body = JSON.stringify(data);
    }

    try {
      const response = await fetch(`${CONFIG.API_BASE_URL}${endpoint}`, options);
      const result = await response.json();
      
      // 如果返回 401 未授权，清除 token 并跳转到登录页
      if (response.status === 401 || result.code === 401) {
        clearToken();
        showMessage('登录已过期，请重新登录', 'error');
        setTimeout(() => {
          window.location.href = '/index.html';
        }, 1500);
        return null;
      }
      
      return result;
    } catch (error) {
      console.error('API 请求错误:', error);
      showMessage('网络请求失败', 'error');
      return null;
    }
  }

  // 认证相关
  static login(username, password) {
    return this.request('POST', '/auth/login', { username, password });
  }

  static logout() {
    return this.request('POST', '/auth/logout');
  }

  // 读者相关
  static getReader(id) {
    return this.request('GET', `/readers/${id}`);
  }

  static getReaders(page = 1, limit = CONFIG.PAGE_SIZE, name = '', id = '') {
    let endpoint = `/readers?page=${page}&limit=${limit}`;
    if (name) {
      endpoint += `&name=${encodeURIComponent(name)}`;
    }
    if (id) {
      endpoint += `&id=${encodeURIComponent(id)}`;
    }
    return this.request('GET', endpoint);
  }

  static getReaderTypes() {
    return this.request('GET', '/reader-types');
  }

  static addReader(data) {
    return this.request('POST', '/readers', data);
  }

  static updateReader(id, data) {
    return this.request('PUT', `/readers/${id}`, data);
  }

  static deleteReader(id) {
    return this.request('DELETE', `/readers/${id}`);
  }

  static getReaderFines(readerId) {
    return this.request('GET', `/readers/${readerId}/fines`);
  }

  static getReaderBorrows(readerId) {
    return this.request('GET', `/readers/${readerId}/borrows`);
  }

  // 出版社相关
  static getPublishers(page = 1, limit = CONFIG.PAGE_SIZE, name = '') {
    let endpoint = `/publishers?page=${page}&limit=${limit}`;
    if (name) {
      endpoint += `&name=${encodeURIComponent(name)}`;
    }
    

    return this.request('GET', endpoint);
  }

  static addPublisher(data) {
    return this.request('POST', '/publishers', data);
  }

  static updatePublisher(id, data) {
    return this.request('PUT', `/publishers/${id}`, data);
  }

  static deletePublisher(id) {
    return this.request('DELETE', `/publishers/${id}`);
  }

  // 图书相关
  static getBooks(page = 1, limit = CONFIG.PAGE_SIZE, title = '', Isbn = '') {
    let endpoint = `/books?page=${page}&limit=${limit}`;
    if (title) {
      endpoint += `&searchTitle=${encodeURIComponent(title)}`;
    }
    if (Isbn) {
      endpoint += `&searchIsbn=${encodeURIComponent(Isbn)}`;
    }
    return this.request('GET', endpoint);
  }

  static getBook(id) {
    return this.request('GET', `/books/${id}`);
  }

  static addBook(data) {
    return this.request('POST', '/books', data);
  }

  static updateBook(id, data) {
    return this.request('PUT', `/books/${id}`, data);
  }

  static deleteBook(id) {
    return this.request('DELETE', `/books/${id}`);
  }

  // 馆藏相关
  static getInventory(page = 1, limit = CONFIG.PAGE_SIZE, title = '') {
    let endpoint = `/inventory?page=${page}&limit=${limit}`;
    if (title) {
      endpoint += `&title=${encodeURIComponent(title)}`;
    }
    return this.request('GET', endpoint);
  }

  static addInventory(data) {
    return this.request('POST', '/inventory', data);
  }

  static updateInventory(id, data) {
    return this.request('PUT', `/inventory/${id}`, data);
  }

  static deleteInventory(id) {
    return this.request('DELETE', `/inventory/${id}`);
  }

  // 借阅相关
  static getBorrows(page = 1, limit = CONFIG.PAGE_SIZE, readerName = '') {
    let endpoint = `/borrows?page=${page}&limit=${limit}`;
    if (readerName) {
      endpoint += `&readerName=${encodeURIComponent(readerName)}`;
    }
    return this.request('GET', endpoint);
  }

  static addBorrow(data) {
    return this.request('POST', '/borrows', data);
  }

  // 归还相关
  static getReturns(page = 1, limit = CONFIG.PAGE_SIZE, searchReader = '') {
    let endpoint = `/returns?page=${page}&limit=${limit}`;
    if (searchReader) {
      endpoint += `&readerName=${encodeURIComponent(searchReader)}`;
    }
    return this.request('GET', endpoint);
  }

  static addReturn(data) {
    return this.request('POST', '/returns', data);
  }

  // 罚款相关
  static getFines(page = 1, limit = CONFIG.PAGE_SIZE, readerName = '', fineStatus = '') {
    let endpoint = `/fines?page=${page}&limit=${limit}`;
    if (readerName) {
      endpoint += `&readerName=${encodeURIComponent(readerName)}`;
    }
    if (fineStatus) {
      endpoint += `&fineStatus=${encodeURIComponent(fineStatus)}`;
    }
    return this.request('GET', endpoint);
  }

  static payFine(fineId, data) {
    return this.request('POST', `/fines/${fineId}/pay`, data);
  }
}
