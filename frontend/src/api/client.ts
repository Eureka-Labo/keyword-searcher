import axios, { AxiosInstance, AxiosError } from 'axios';

const API_URL = import.meta.env.VITE_API_URL || '';

class ApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: `${API_URL}/api`,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    this.client.interceptors.request.use((config) => {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
      return config;
    });

    this.client.interceptors.response.use(
      (response) => response,
      (error: AxiosError) => {
        if (error.response?.status === 401) {
          localStorage.removeItem('token');
          localStorage.removeItem('user');
          window.location.href = '/login';
        }
        return Promise.reject(error);
      }
    );
  }

  // Auth
  async register(email: string, password: string, name: string) {
    const response = await this.client.post('/auth/register', { email, password, name });
    return response.data;
  }

  async login(email: string, password: string) {
    const response = await this.client.post('/auth/login', { email, password });
    return response.data;
  }

  async adminLogin(email: string, password: string) {
    const response = await this.client.post('/auth/admin/login', { email, password });
    return response.data;
  }

  // Legacy Keywords API (for backward compatibility)
  async getKeywords() {
    const response = await this.client.get('/keywords');
    return response.data;
  }

  async createKeyword(keyword: string, searchEngines: string[], targetPosition: number) {
    const response = await this.client.post('/keywords', { keyword, search_engines: searchEngines, target_position: targetPosition });
    return response.data;
  }

  async updateKeyword(id: string, keyword: string, searchEngines: string[], targetPosition: number, isActive: boolean) {
    const response = await this.client.put(`/keywords/${id}`, { keyword, search_engines: searchEngines, target_position: targetPosition, is_active: isActive });
    return response.data;
  }

  async deleteKeyword(id: string) {
    const response = await this.client.delete(`/keywords/${id}`);
    return response.data;
  }

  async getRankings(keywordId: string) {
    const response = await this.client.get(`/keywords/${keywordId}/rankings`);
    return response.data;
  }

  // Keyword Groups API (new system)
  async getKeywordGroups() {
    const response = await this.client.get('/keyword-groups');
    return response.data;
  }

  async createKeywordGroup(baseKeyword: string, searchEngines: string[], targetPosition: number) {
    const response = await this.client.post('/keyword-groups', { 
      base_keyword: baseKeyword, 
      search_engines: searchEngines, 
      target_position: targetPosition 
    });
    return response.data;
  }

  async updateKeywordGroup(id: string, baseKeyword: string, searchEngines: string[], targetPosition: number, isActive: boolean) {
    const response = await this.client.put(`/keyword-groups/${id}`, { 
      base_keyword: baseKeyword, 
      search_engines: searchEngines, 
      target_position: targetPosition,
      is_active: isActive
    });
    return response.data;
  }

  async deleteKeywordGroup(id: string) {
    const response = await this.client.delete(`/keyword-groups/${id}`);
    return response.data;
  }

  // Variations API
  async addVariation(groupId: string, additionalKeyword: string) {
    const response = await this.client.post(`/keyword-groups/${groupId}/variations`, { 
      additional_keyword: additionalKeyword 
    });
    return response.data;
  }

  async updateVariation(groupId: string, variationId: string, additionalKeyword: string) {
    const response = await this.client.put(`/keyword-groups/${groupId}/variations/${variationId}`, { 
      additional_keyword: additionalKeyword 
    });
    return response.data;
  }

  async deleteVariation(groupId: string, variationId: string) {
    const response = await this.client.delete(`/keyword-groups/${groupId}/variations/${variationId}`);
    return response.data;
  }

  async getVariationRankings(groupId: string, variationId: string) {
    const response = await this.client.get(`/keyword-groups/${groupId}/variations/${variationId}/rankings`);
    return response.data;
  }

  async refreshSearchVolume(groupId: string) {
    const response = await this.client.post(`/keyword-groups/${groupId}/refresh-volume`);
    return response.data;
  }

  async getGroupSearchHistory(groupId: string, limit: number = 20) {
    const response = await this.client.get(`/keyword-groups/${groupId}/search-history`, { params: { limit } });
    return response.data;
  }

  // Suggestions API (no auth required)
  async getSuggestions(keyword: string) {
    const response = await this.client.get('/suggestions', { params: { keyword } });
    return response.data;
  }

  // Reports
  async generatePDF(keywordId: string): Promise<Blob> {
    const response = await this.client.get(`/keywords/${keywordId}/report/pdf`, {
      responseType: 'blob',
    });
    return response.data;
  }

  async generateExcel(keywordId: string): Promise<Blob> {
    const response = await this.client.get(`/keywords/${keywordId}/report/excel`, {
      responseType: 'blob',
    });
    return response.data;
  }

  // Search Tracking API
  async getSearchStats() {
    const response = await this.client.get('/search-tracking/stats');
    return response.data;
  }

  async getRecentSessions(limit: number = 10) {
    const response = await this.client.get('/search-tracking/sessions', { params: { limit } });
    return response.data;
  }

  // Target Keywords API
  async getTargetKeywords() {
    const response = await this.client.get('/target-keywords');
    return response.data;
  }

  async getTargetKeywordsByGroup(groupId: string) {
    const response = await this.client.get(`/target-keywords/group/${groupId}`);
    return response.data;
  }

  async createTargetKeyword(groupId: string, targetPhrase: string, searchEngines: string[], targetPosition: number, dailyCheckCount?: number) {
    const response = await this.client.post('/target-keywords', {
      group_id: groupId,
      target_phrase: targetPhrase,
      search_engines: searchEngines,
      target_position: targetPosition,
      daily_check_count: dailyCheckCount
    });
    return response.data;
  }

  async updateTargetKeyword(id: string, targetPhrase: string, searchEngines: string[], targetPosition: number, isActive: boolean, dailyCheckCount?: number) {
    const response = await this.client.put(`/target-keywords/${id}`, {
      target_phrase: targetPhrase,
      search_engines: searchEngines,
      target_position: targetPosition,
      is_active: isActive,
      daily_check_count: dailyCheckCount
    });
    return response.data;
  }

  async deleteTargetKeyword(id: string) {
    const response = await this.client.delete(`/target-keywords/${id}`);
    return response.data;
  }

  async subscribeTargetKeyword(id: string, months: number) {
    const response = await this.client.post(`/target-keywords/${id}/subscribe`, { months });
    return response.data;
  }

  async unsubscribeTargetKeyword(id: string) {
    const response = await this.client.post(`/target-keywords/${id}/unsubscribe`);
    return response.data;
  }

  async getTargetKeywordRanks(id: string) {
    const response = await this.client.get(`/target-keywords/${id}/ranks`);
    return response.data;
  }

  async getTargetKeyword(id: string) {
    const response = await this.client.get(`/target-keywords/${id}`);
    return response.data;
  }

  async getAutocompleteHistory(id: string, limit: number = 20) {
    const response = await this.client.get(`/target-keywords/${id}/autocomplete`, { params: { limit } });
    return response.data;
  }

  async getTargetRankHistory(id: string, limit: number = 20) {
    const response = await this.client.get(`/target-keywords/${id}/ranks`, { params: { limit } });
    return response.data;
  }
}

export const api = new ApiClient();
