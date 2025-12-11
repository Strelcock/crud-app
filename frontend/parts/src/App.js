// App.jsx
import React, { useState, useEffect } from 'react';
import './App.css';

const API_URL = 'http://localhost:8080';

function App() {
  const [allParts, setAllParts] = useState([]);
  const [filteredParts, setFilteredParts] = useState([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [formData, setFormData] = useState({ id: '', name: '', image: '' });
  const [imagePreview, setImagePreview] = useState('');
  const [searchId, setSearchId] = useState('');
  const [isEditing, setIsEditing] = useState(false);
  const [loading, setLoading] = useState(false);

  // Загрузка всех запчастей при монтировании
  useEffect(() => {
    fetchAllParts();
  }, []);

  // Фильтрация при изменении поискового запроса
  useEffect(() => {
    filterParts();
  }, [searchQuery, allParts]);

  const fetchAllParts = async () => {
    setLoading(true);
    try {
      const response = await fetch(`${API_URL}/parts`);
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
      const response = await fetch(`${API_URL}/part/${searchId}`);
      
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
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          id: formData.id,
          name: formData.name,
          image: formData.image,
        }),
      });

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
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          id: formData.id,
          name: formData.name,
          image: formData.image,
        }),
      });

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
      });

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

  return (
    <div className="container">
      <h1>🔧 Каталог автозапчастей</h1>

      {/* Форма поиска по ID для редактирования */}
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

      {/* Форма создания/редактирования */}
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

      {/* Каталог с поиском */}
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
