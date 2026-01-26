// App.jsx
import React, { useState, useEffect } from 'react';
import './App.css';

const API_URL = 'http://localhost:8080';

function App() {
  const [token, setToken] = useState(localStorage.getItem('token') || '');
  const [isLoggedIn, setIsLoggedIn] = useState(!!localStorage.getItem('token'));
  const [showRegister, setShowRegister] = useState(false);
  const [loginData, setLoginData] = useState({ email: '', password: '' });
  const [registerData, setRegisterData] = useState({
    email: '',
    password: '',
    full_name: '',
    phone: '',
    role: 'employee'
  });
  
  const [allParts, setAllParts] = useState([]);
  const [filteredParts, setFilteredParts] = useState([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [formData, setFormData] = useState({ id: '', name: '', image: '' });
  const [imagePreview, setImagePreview] = useState('');
  const [searchId, setSearchId] = useState('');
  const [isEditing, setIsEditing] = useState(false);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (isLoggedIn) {
      fetchAllParts();
    }
  }, [isLoggedIn]);

  useEffect(() => {
    filterParts();
  }, [searchQuery, allParts]);

  const handleRegister = async (e) => {
    e.preventDefault();
    
    try {
      const response = await fetch(`${API_URL}/users`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          email: registerData.email,
          password: registerData.password,
          full_name: registerData.full_name || null,
          phone: registerData.phone || null,
          role: registerData.role
        }),
      });

      if (response.ok) {
        alert('Регистрация успешна! Теперь войдите');
        setShowRegister(false);
        setRegisterData({
          email: '',
          password: '',
          full_name: '',
          phone: '',
          role: 'employee'
        });
      } else {
        const errorText = await response.text();
        alert(`Ошибка регистрации: ${errorText}`);
      }
    } catch (error) {
      console.error('Ошибка регистрации:', error);
      alert('Ошибка регистрации');
    }
  };

  const handleLogin = async (e) => {
    e.preventDefault();
    
    try {
      const response = await fetch(`${API_URL}/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(loginData),
      });

      if (response.ok) {
        const data = await response.json();
        
        localStorage.setItem('token', data.token);
        setToken(data.token);
        setIsLoggedIn(true);
        setLoginData({ email: '', password: '' });
        alert('Успешный вход');
      } else {
        alert('Неверные учетные данные');
      }
    } catch (error) {
      console.error('Ошибка входа:', error);
      alert('Ошибка входа');
    }
  };

  const handleLogout = () => {
    localStorage.removeItem('token');
    setToken('');
    setIsLoggedIn(false);
    setAllParts([]);
    setFilteredParts([]);
    resetForm();
  };

  const getAuthHeaders = () => ({
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${token}`
  });

  const fetchAllParts = async () => {
    setLoading(true);
    try {
      const response = await fetch(`${API_URL}/parts`, {
        headers: getAuthHeaders()
      });
      
      if (response.status === 401) {
        handleLogout();
        return;
      }
      
      if (response.ok) {
        const data = await response.json();
        const normalized = data.map(part => ({
          id: part.ID || part.id,
          name: part.Name || part.name,
          image: part.Image || part.image
        }));
        setAllParts(normalized);
      } else {
        console.error('Ошибка загрузки каталога');
      }
    } catch (error) {
      console.error('Ошибка загрузки:', error);
    } finally {
      setLoading(false);
    }
  };

  const filterParts = () => {
    if (!searchQuery.trim()) {
      setFilteredParts(allParts);
      return;
    }

    const query = searchQuery.toLowerCase();
    const filtered = allParts.filter(part => 
      part.id.toLowerCase().includes(query) ||
      part.name.toLowerCase().includes(query)
    );
    setFilteredParts(filtered);
  };

  const handleSearchById = async () => {
    if (!searchId.trim()) {
      alert('Введи артикул');
      return;
    }

    try {
      const response = await fetch(`${API_URL}/part/${searchId}`, {
        headers: getAuthHeaders()
      });
      
      if (response.status === 401) {
        handleLogout();
        return;
      }
      
      if (!response.ok) {
        alert('Запчасть не найдена');
        return;
      }

      const part = await response.json();
      
      setFormData({ 
        id: part.ID || '', 
        name: part.Name || '', 
        image: part.Image || '' 
      });
      setImagePreview(part.Image || '');
      setIsEditing(true);
      setSearchId('');
    } catch (error) {
      console.error('Ошибка поиска:', error);
      alert('Ошибка поиска');
    }
  };

  const handleCreate = async (e) => {
    e.preventDefault();
    
    try {
      const response = await fetch(`${API_URL}/part`, {
        method: 'POST',
        headers: getAuthHeaders(),
        body: JSON.stringify({
          id: formData.id,
          name: formData.name,
          image: formData.image,
        }),
      });

      if (response.status === 401) {
        handleLogout();
        return;
      }

      if (response.ok) {
        alert('Запчасть создана');
        resetForm();
        fetchAllParts();
      } else {
        const errorText = await response.text();
        alert(`Ошибка создания: ${errorText}`);
      }
    } catch (error) {
      console.error('Ошибка создания:', error);
      alert('Ошибка создания');
    }
  };

  const handleUpdate = async (e) => {
    e.preventDefault();

    if (!formData.id.trim()) {
      alert('Артикул не может быть пустым');
      return;
    }

    try {
      const response = await fetch(`${API_URL}/part`, {
        method: 'PUT',
        headers: getAuthHeaders(),
        body: JSON.stringify({
          id: formData.id,
          name: formData.name,
          image: formData.image,
        }),
      });

      if (response.status === 401) {
        handleLogout();
        return;
      }

      if (response.ok) {
        alert('Запчасть обновлена');
        resetForm();
        fetchAllParts();
      } else {
        const errorText = await response.text();
        alert(`Ошибка обновления: ${errorText}`);
      }
    } catch (error) {
      console.error('Ошибка обновления:', error);
      alert('Ошибка обновления');
    }
  };

  const handleDelete = async (id) => {
    if (!window.confirm(`Удалить запчасть ${id}?`)) return;

    try {
      const response = await fetch(`${API_URL}/part/${id}`, {
        method: 'DELETE',
        headers: getAuthHeaders(),
      });

      if (response.status === 401) {
        handleLogout();
        return;
      }

      if (response.ok) {
        alert('Запчасть удалена');
        
        if (formData.id === id) {
          resetForm();
        }
        
        fetchAllParts();
      } else {
        const errorText = await response.text();
        alert(`Ошибка удаления: ${errorText}`);
      }
    } catch (error) {
      console.error('Ошибка удаления:', error);
      alert('Ошибка удаления');
    }
  };

  const resetForm = () => {
    setFormData({ id: '', name: '', image: '' });
    setImagePreview('');
    setIsEditing(false);
  };

  const handleSubmit = isEditing ? handleUpdate : handleCreate;

  if (!isLoggedIn) {
    if (showRegister) {
      return (
        <div className="container">
          <div className="login-form">
            <h1>📝 Регистрация</h1>
            <form onSubmit={handleRegister}>
              <input
                type="email"
                placeholder="Email *"
                value={registerData.email}
                onChange={(e) => setRegisterData({ ...registerData, email: e.target.value })}
                required
              />
              <input
                type="password"
                placeholder="Пароль *"
                value={registerData.password}
                onChange={(e) => setRegisterData({ ...registerData, password: e.target.value })}
                required
              />
              <input
                type="text"
                placeholder="ФИО (необязательно)"
                value={registerData.full_name}
                onChange={(e) => setRegisterData({ ...registerData, full_name: e.target.value })}
              />
              <input
                type="tel"
                placeholder="Телефон (необязательно)"
                value={registerData.phone}
                onChange={(e) => setRegisterData({ ...registerData, phone: e.target.value })}
              />
              <select
                value={registerData.role}
                onChange={(e) => setRegisterData({ ...registerData, role: e.target.value })}
              >
                <option value="employee">Сотрудник</option>
                <option value="manager">Менеджер</option>
                <option value="admin">Администратор</option>
              </select>
              <button type="submit" className="btn-primary">Зарегистрироваться</button>
              <button 
                type="button" 
                className="btn-link" 
                onClick={() => setShowRegister(false)}
              >
                Уже есть аккаунт? Войти
              </button>
            </form>
          </div>
        </div>
      );
    }

    return (
      <div className="container">
        <div className="login-form">
          <h1>🔐 Вход в систему</h1>
          <form onSubmit={handleLogin}>
            <input
              type="email"
              placeholder="Email"
              value={loginData.email}
              onChange={(e) => setLoginData({ ...loginData, email: e.target.value })}
              required
            />
            <input
              type="password"
              placeholder="Пароль"
              value={loginData.password}
              onChange={(e) => setLoginData({ ...loginData, password: e.target.value })}
              required
            />
            <button type="submit" className="btn-primary">Войти</button>
            <button 
              type="button" 
              className="btn-link" 
              onClick={() => setShowRegister(true)}
            >
              Нет аккаунта? Зарегистрироваться
            </button>
          </form>
        </div>
      </div>
    );
  }

  return (
    <div className="container">
      <div className="header-bar">
        <h1>🔧 Каталог автозапчастей</h1>
        <button onClick={handleLogout} className="btn-logout">Выйти</button>
      </div>

      <div className="search-box">
        <input
          type="text"
          placeholder="Найти по артикулу для редактирования"
          value={searchId}
          onChange={(e) => setSearchId(e.target.value)}
          onKeyPress={(e) => e.key === 'Enter' && handleSearchById()}
        />
        <button onClick={handleSearchById}>🔍 Найти</button>
      </div>

      <form onSubmit={handleSubmit} className="form">
        <h2>{isEditing ? '✏️ Редактирование запчасти' : '➕ Создание запчасти'}</h2>
        
        <input
          type="text"
          placeholder="Артикул (ID)"
          value={formData.id}
          onChange={(e) => setFormData({ ...formData, id: e.target.value })}
          disabled={isEditing}
          required
        />
        <input
          type="text"
          placeholder="Название"
          value={formData.name}
          onChange={(e) => setFormData({ ...formData, name: e.target.value })}
          required
        />
        <textarea
          placeholder="URL изображения или base64"
          value={formData.image}
          onChange={(e) => {
            const value = e.target.value;
            setFormData({ ...formData, image: value });
            setImagePreview(value);
          }}
          rows="3"
        />

        {imagePreview && (
          <div className="preview-container">
            <p>Превью:</p>
            <img 
              src={imagePreview} 
              alt="Preview" 
              className="preview"
              onError={() => console.error('Ошибка загрузки превью')}
            />
          </div>
        )}

        <div className="button-group">
          <button type="submit" className="btn-primary">
            {isEditing ? '💾 Обновить' : '➕ Создать'}
          </button>
          {isEditing && (
            <button type="button" onClick={resetForm} className="btn-secondary">
              ❌ Отмена
            </button>
          )}
        </div>
      </form>

      <div className="catalog">
        <div className="catalog-header">
          <h2>📦 Каталог ({filteredParts.length} из {allParts.length})</h2>
          <div className="catalog-search">
            <input
              type="text"
              placeholder="🔎 Поиск по артикулу или названию..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
            />
            {searchQuery && (
              <button 
                className="clear-search"
                onClick={() => setSearchQuery('')}
              >
                ❌
              </button>
            )}
          </div>
        </div>

        {loading ? (
          <div className="loading">Загрузка...</div>
        ) : filteredParts.length === 0 ? (
          <div className="empty-message">
            {searchQuery 
              ? `Ничего не найдено по запросу "${searchQuery}"` 
              : 'Каталог пуст. Создай первую запчасть.'}
          </div>
        ) : (
          <div className="parts-grid">
            {filteredParts.map((part) => (
              <div key={part.id} className="part-card">
                {part.image && (
                  <img 
                    src={part.image} 
                    alt={part.name}
                    onError={(e) => {
                      e.target.style.display = 'none';
                    }}
                  />
                )}
                <h3>{part.name}</h3>
                <p className="part-id">Артикул: {part.id}</p>
                
                <div className="button-group">
                  <button 
                    onClick={() => {
                      setFormData({ 
                        id: part.id, 
                        name: part.name, 
                        image: part.image 
                      });
                      setImagePreview(part.image);
                      setIsEditing(true);
                      window.scrollTo({ top: 0, behavior: 'smooth' });
                    }}
                    className="btn-edit"
                  >
                    ✏️ Изменить
                  </button>
                  <button 
                    onClick={() => handleDelete(part.id)}
                    className="btn-delete"
                  >
                    🗑️ Удалить
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

export default App;
