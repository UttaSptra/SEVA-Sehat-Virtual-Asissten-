// @ts-nocheck
import React, { useState, useEffect } from 'react';
import {
  User,
  X,
  Send,
  Plus,
  Trash2,
  Menu,
  LogOut,
  Activity,
  FileText,
  TrendingUp,
  Calendar,
} from 'lucide-react';

import SevaLogoFull from './assets/seva-logo-full.png';
import SevaMascot from './assets/seva-mascot.png';
const UI_COLORS = {
  primary: '#00C58E',        
  primaryDark: '#09A36C',  
  accent: '#03BDAA',         
  text: '#4A4A4A',
  placeholder: '#9CA3AF',
  cardBg: '#FFFFFF',
  pageBg: '#F5F7FA',
};

const buttonPrimaryClass =
  'w-full py-3.5 text-white text-sm font-semibold rounded-full shadow-md hover:shadow-lg transition-all disabled:opacity-50';

const inputClass =
  'w-full px-4 py-3 bg-[#F6F6F6] border border-[#E5E7EB] rounded-lg text-sm text-gray-700 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-[#00C58E] focus:border-transparent transition-all';

const API_BASE_URL = 'http://localhost:5000';

const SevaWebsite = () => {
  const [currentPage, setCurrentPage] = useState<'splash' | 'welcome' | 'signup' | 'login' | 'healthlog' | 'history' | 'analysis' | 'chat' | 'admin'>('splash');
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [isAdmin, setIsAdmin] = useState(false);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [knowledgeList, setKnowledgeList] = useState<any[]>([]);
  const [knowledgeTitle, setKnowledgeTitle] = useState('');
  const [knowledgeTags, setKnowledgeTags] = useState('');
  const [knowledgeSourceType, setKnowledgeSourceType] = useState('text'); // 'text' | 'url' | 'file'
  const [knowledgeContent, setKnowledgeContent] = useState('');
  const [knowledgeUrl, setKnowledgeUrl] = useState('');
  const [knowledgeFile, setKnowledgeFile] = useState<File | null>(null);
  const [isUploadingKnowledge, setIsUploadingKnowledge] = useState(false);

  const [healthIndicators, setHealthIndicators] = useState([
    { id: 'sleep_hours', label: 'Jam Tidur', type: 'number', placeholder: '8', key: 'sleep_hours' },
    { id: 'stress_level', label: 'Level Stress (1-10)', type: 'number', placeholder: '5', key: 'stress_level' },
    { id: 'steps', label: 'Langkah Harian', type: 'number', placeholder: '8000', key: 'steps' },
    { id: 'heart_rate', label: 'Detak Jantung (bpm)', type: 'number', placeholder: '70', key: 'heart_rate' },
    { id: 'blood_pressure', label: 'Tekanan Darah (mmHg)', type: 'text', placeholder: '120/80', key: 'blood_pressure' },
    { id: 'weight', label: 'Berat Badan (kg)', type: 'number', placeholder: '65', key: 'data.weight' },
    { id: 'height', label: 'Tinggi Badan (cm)', type: 'number', placeholder: '170', key: 'data.height' },
    { id: 'blood_sugar', label: 'Gula Darah (mg/dL)', type: 'number', placeholder: '90', key: 'data.blood_sugar' },
  ]);

  const [healthData, setHealthData] = useState<any>({});
  const [analysisResult, setAnalysisResult] = useState<any>(null);
  const [riskData, setRiskData] = useState<any>(null);
  const [healthHistory, setHealthHistory] = useState<any[]>([]);
  const [todayHealthLog, setTodayHealthLog] = useState<any>(null);

  const [chatMessages, setChatMessages] = useState<{ sender: 'user' | 'seva'; text: string }[]>([
    { sender: 'seva', text: 'Halo! Saya SEVA, asisten kesehatan virtual Anda. Ada yang bisa saya bantu hari ini?' },
  ]);
  const [currentMessage, setCurrentMessage] = useState('');

  const [loginEmail, setLoginEmail] = useState('');
  const [loginPassword, setLoginPassword] = useState('');
  const [signupName, setSignupName] = useState('');
  const [signupEmail, setSignupEmail] = useState('');
  const [signupPassword, setSignupPassword] = useState('');
  const [newLabel, setNewLabel] = useState('');
  const [newType, setNewType] = useState<'text' | 'number'>('text');
  const [newPlaceholder, setNewPlaceholder] = useState('');

  const apiCall = async (endpoint: string, options: any = {}) => {
    const headers: any = {
      'Content-Type': 'application/json',
      ...(token && { Authorization: `Bearer ${token}` }),
      ...options.headers,
    };

    const res = await fetch(`${API_BASE_URL}${endpoint}`, {
      ...options,
      headers,
    });

    if (!res.ok) {
      let errorBody: any = {};
      try {
        errorBody = await res.json();
      } catch {
      }
      throw new Error(errorBody.error || errorBody.message || 'Request failed');
    }
    return res.json();
  };

  const loadChatHistory = async () => {
    try {
      const data = await apiCall('/ai/chat/history');
      if (data.messages && Array.isArray(data.messages) && data.messages.length > 0) {
        const mapped = data.messages.map((m: any) => ({
          sender: m.role === 'user' ? 'user' : 'seva',
          text: m.message,
        }));
        setChatMessages(mapped);
      } else {
        setChatMessages([
          { sender: 'seva', text: 'Halo! Saya SEVA, asisten kesehatan virtual Anda. Ada yang bisa saya bantu hari ini?' },
        ]);
      }
    } catch (err) {
      console.error('Gagal load history chat', err);
      setChatMessages([
        { sender: 'seva', text: 'Halo! Saya SEVA, asisten kesehatan virtual Anda. Ada yang bisa saya bantu hari ini?' },
      ]);
    }
  };

  const apiFormCall = async (endpoint: string, formData: FormData) => {
    const headers: Record<string, string> = {};
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const response = await fetch(`${API_BASE_URL}${endpoint}`, {
      method: 'POST',
      headers, 
      body: formData,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({}));
      throw new Error(error.message || 'Request failed');
    }

    return response.json();
  };

  useEffect(() => {
    if (currentPage === 'knowledge' && token) {
      fetchKnowledgeList();
    }
  }, [currentPage, token]);

  useEffect(() => {
    const saved = localStorage.getItem('seva_token');
    if (saved) setToken(saved);
  }, []);

  useEffect(() => {
    if (token && currentPage === 'healthlog') {
      fetchTodayHealthLog();
    }
  }, [token, currentPage]);

  useEffect(() => {
    if (token && currentPage === 'chat') {
      loadChatHistory();
    }
  }, [token, currentPage]);

  const fetchTodayHealthLog = async () => {
    try {
        const data = await apiCall('/health/today');
      if (data && (data as any).id) {
        setTodayHealthLog(data);

        const formData = {
          sleep_hours: data.sleep_hours,
          stress_level: data.stress_level,
          steps: data.steps,
          heart_rate: data.heart_rate,
          blood_pressure: data.blood_pressure,
          weight: data.data?.weight,
          height: data.data?.height,
          blood_sugar: data.data?.blood_sugar,
        };
          setHealthData(formData);
      }
    } catch (error) {
      console.log('No health log for today yet');
    }
  };

  const fetchHealthHistory = async () => {
    try {
      const data = await apiCall('/health/history');

      const logs = Array.isArray(data) ? data : (data as any).logs || [];

      setHealthHistory(logs);
    } catch (error) {
      console.error(error);
      alert('Gagal memuat riwayat kesehatan');
    }
  };

  const handleRegister = async () => {
    if (!signupName || !signupEmail || !signupPassword) {
      alert('Semua field harus diisi!');
      return;
    }
    setIsLoading(true);
    try {
      await apiCall('/register', {
        method: 'POST',
        body: JSON.stringify({
          name: signupName,
          email: signupEmail,
          password: signupPassword,
        }),
      });
      alert('Registrasi berhasil! Silakan login.');
      setCurrentPage('login');
      setSignupName('');
      setSignupEmail('');
      setSignupPassword('');
    } catch (err: any) {
      alert(err.message || 'Registrasi gagal');
    } finally {
      setIsLoading(false);
    }
  };

  const handleLogin = async () => {
    if (!loginEmail || !loginPassword) {
      alert('Email dan password harus diisi!');
      return;
    }
    setIsLoading(true);
    try {
      const data = await apiCall('/login', {
        method: 'POST',
        body: JSON.stringify({
          email: loginEmail,
          password: loginPassword,
        }),
      });
      setToken(data.token);
      localStorage.setItem('seva_token', data.token);
      setCurrentPage('healthlog');
      setLoginEmail('');
      setLoginPassword('');
    } catch (err: any) {
      alert(err.message || 'Login gagal');
    } finally {
      setIsLoading(false);
    }
  };

  const fetchKnowledgeList = async () => {
  try {
    const data = await apiCall('/knowledge/list');
    if (Array.isArray(data)) {
      setKnowledgeList(data);
    } else {
      setKnowledgeList([]);
    }
  } catch (error) {
    console.error('Gagal load knowledge list', error);
  }
};

const handleKnowledgeUpload = async () => {
  if (!knowledgeTitle.trim()) {
    alert('Judul wajib diisi');
    return;
  }

  if (knowledgeSourceType === 'text' && !knowledgeContent.trim()) {
    alert('Isi teks wajib diisi');
    return;
  }

  if (knowledgeSourceType === 'url' && !knowledgeUrl.trim()) {
    alert('URL wajib diisi');
    return;
  }

  if (knowledgeSourceType === 'file' && !knowledgeFile) {
    alert('File PDF wajib dipilih');
    return;
  }

  const formData = new FormData();
    formData.append('title', knowledgeTitle);
    if (knowledgeTags.trim()) formData.append('tags', knowledgeTags);
    formData.append('source_type', knowledgeSourceType);

    if (knowledgeSourceType === 'text') {
      formData.append('content', knowledgeContent);
    } else if (knowledgeSourceType === 'url') {
      formData.append('url', knowledgeUrl);
    } else if (knowledgeSourceType === 'file' && knowledgeFile) {
      formData.append('file', knowledgeFile);
    }

    setIsUploadingKnowledge(true);
    try {
      await apiFormCall('/knowledge/import', formData);
      alert('Knowledge berhasil di-upload');

      // reset form
      setKnowledgeTitle('');
      setKnowledgeTags('');
      setKnowledgeContent('');
      setKnowledgeUrl('');
      setKnowledgeFile(null);
      setKnowledgeSourceType('text');

      // reload list
      fetchKnowledgeList();
    } catch (err: any) {
      alert(err.message || 'Gagal upload knowledge');
    } finally {
      setIsUploadingKnowledge(false);
    }
  };


  const handleSubmitHealthLog = async () => {
    setIsLoading(true);
    try {
      const payload = {
        sleep_hours: parseFloat(healthData.sleep_hours) || 0,
        stress_level: parseFloat(healthData.stress_level) || 0,
        steps: parseFloat(healthData.steps) || 0,
        heart_rate: parseFloat(healthData.heart_rate) || 0,
        blood_pressure: healthData.blood_pressure || '',
        health_score: 0,
        data: {
          weight: parseFloat(healthData.weight) || 0,
          height: parseFloat(healthData.height) || 0,
          blood_sugar: parseFloat(healthData.blood_sugar) || 0,
        },
      };

      await apiCall('/health', {
        method: 'POST',
        body: JSON.stringify(payload),
      });

      alert('Data kesehatan berhasil disimpan!');
      await handleAnalyze();
    } catch (err: any) {
      alert(err.message || 'Gagal menyimpan data kesehatan');
      setIsLoading(false);
    }
  };

  const handleAnalyze = async () => {
    setIsLoading(true);
    try {
      const analysisData = await apiCall('/ai/analyze', {
        method: 'POST',
      });
      setAnalysisResult(analysisData.analysis);
      const riskResult = await apiCall('/risk/today');
      setRiskData(riskResult.risk);
      setCurrentPage('analysis');
    } catch (err: any) {
      alert(err.message || 'Gagal melakukan analisis');
    } finally {
      setIsLoading(false);
    }
  };

  const handleSendMessage = async () => {
    if (!currentMessage.trim()) return;

    const userMessage = { sender: 'user' as const, text: currentMessage };
    setChatMessages((prev) => [...prev, userMessage]);
    const messageText = currentMessage;
    setCurrentMessage('');

    setIsLoading(true);
    try {
      const data = await apiCall('/ai/chat', {
        method: 'POST',
        body: JSON.stringify({ message: messageText }),
      });
      const sevaMessage = {
        sender: 'seva' as const,
        text: data.reply || 'Maaf, saya tidak dapat merespons saat ini.',
      };
      setChatMessages((prev) => [...prev, sevaMessage]);
    } catch {
      setChatMessages((prev) => [
        ...prev,
        { sender: 'seva', text: 'Maaf, terjadi kesalahan. Silakan coba lagi.' },
      ]);
    } finally {
      setIsLoading(false);
    }
  };

  const handleLogout = () => {
    setToken(null);
    localStorage.removeItem('seva_token');
    setCurrentPage('welcome');
    setHealthData({});
    setAnalysisResult(null);
    setRiskData(null);
    setChatMessages([
      { sender: 'seva', text: 'Halo! Saya SEVA, asisten kesehatan virtual Anda. Ada yang bisa saya bantu hari ini?' },
    ]);
  };

  // ----------------- UI SCREEN -----------------

  if (currentPage === 'splash') {
    return (
      <div className="min-h-screen flex items-center justify-center bg-white">
        <div className="flex flex-col items-center space-y-6">
          <img
            src={SevaLogoFull}
            alt="SEVA logo"
            className="w-[260px] h-auto"
          />
          <p className="text-sm text-gray-500 tracking-wide">
            Sehat Virtual Asisten
          </p>
          <button
            onClick={() => setCurrentPage('welcome')}
            className={`${buttonPrimaryClass} w-40`}
            style={{
              background: `linear-gradient(90deg, ${UI_COLORS.primary} 0%, ${UI_COLORS.primaryDark} 100%)`,
            }}
          >
            Mulai
          </button>
        </div>
      </div>
    );
  }

  if (currentPage === 'welcome') {
    return (
      <div className="min-h-screen flex items-center justify-center" style={{ backgroundColor: UI_COLORS.pageBg }}>
        <div className="w-full max-w-lg bg-white rounded-3xl shadow-md px-12 py-10 text-center">
          <div className="flex flex-col items-center space-y-4 mb-8">
            <img src={SevaLogoFull} alt="SEVA" className="w-40 h-auto" />
            <p className="text-xs text-gray-400 tracking-wide -mt-2">
              Sehat Virtual Asisten
            </p>
          </div>

          <h2 className="text-2xl font-semibold mb-2 text-gray-800">
            Hallo, selamat datang!
          </h2>
          <p className="text-sm text-gray-500 mb-8">
            Di sini kamu bisa cek, pantau, dan dapat saran kesehatan
            preventif bersama SEVA.
          </p>

          <button
            onClick={() => setCurrentPage('login')}
            className={`${buttonPrimaryClass}`}
            style={{
              background: `linear-gradient(90deg, ${UI_COLORS.primary} 0%, ${UI_COLORS.primaryDark} 100%)`,
            }}
          >
            Masuk
          </button>

          <button
            onClick={() => setCurrentPage('signup')}
            className="w-full py-3 mt-3 text-sm font-semibold rounded-full border border-[#00C58E] text-[#00C58E] hover:bg-[#ECFDF5] transition-all"
          >
            Daftar akun baru
          </button>
        </div>
      </div>
    );
  }

  if (currentPage === 'signup') {
    return (
      <div className="min-h-screen flex items-center justify-center" style={{ backgroundColor: UI_COLORS.pageBg }}>
        <div className="w-full max-w-lg bg-white rounded-3xl shadow-md px-10 py-10">
          <div className="text-center mb-8">
            <img src={SevaLogoFull} alt="SEVA" className="w-40 h-auto mx-auto mb-4" />
            <h2 className="text-xl font-semibold text-gray-800">Daftar Sekarang!</h2>
            <p className="text-xs text-gray-500 mt-1">
              Masukkan data personal untuk membuat akun SEVA.
            </p>
          </div>

          <div className="space-y-4">
            <div>
              <label className="block text-xs font-semibold text-gray-600 mb-1.5">Nama Lengkap</label>
              <input
                type="text"
                placeholder="Nama lengkap sesuai KTP"
                value={signupName}
                onChange={(e) => setSignupName(e.target.value)}
                className={inputClass}
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-gray-600 mb-1.5">Email</label>
              <input
                type="email"
                placeholder="contoh@email.com"
                value={signupEmail}
                onChange={(e) => setSignupEmail(e.target.value)}
                className={inputClass}
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-gray-600 mb-1.5">Password</label>
              <input
                type="password"
                placeholder="Minimal 8 karakter"
                value={signupPassword}
                onChange={(e) => setSignupPassword(e.target.value)}
                className={inputClass}
              />
            </div>

            <button
              onClick={handleRegister}
              disabled={isLoading}
              className={buttonPrimaryClass}
              style={{
                background: `linear-gradient(90deg, ${UI_COLORS.primary} 0%, ${UI_COLORS.primaryDark} 100%)`,
              }}
            >
              {isLoading ? 'Mendaftar...' : 'Daftar'}
            </button>
          </div>

          <div className="text-center mt-5">
            <button
              onClick={() => setCurrentPage('login')}
              className="text-xs text-[#00C58E] font-medium hover:underline"
            >
              Sudah punya akun? Masuk
            </button>
          </div>
        </div>
      </div>
    );
  }

  if (currentPage === 'login') {
    return (
      <div className="min-h-screen flex items-center justify-center" style={{ backgroundColor: UI_COLORS.pageBg }}>
        <div className="w-full max-w-md bg-white rounded-3xl shadow-md px-10 py-10">
          <div className="text-center mb-8">
            <h2 className="text-2xl font-semibold text-gray-800 mb-2">Masuk</h2>
            <p className="text-xs text-gray-500">
              Gunakan email dan password yang telah terdaftar.
            </p>
          </div>

          <div className="space-y-4">
            <div>
              <label className="block text-xs font-semibold text-gray-600 mb-1.5">Email</label>
              <input
                type="email"
                placeholder="contoh@email.com"
                value={loginEmail}
                onChange={(e) => setLoginEmail(e.target.value)}
                className={inputClass}
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-gray-600 mb-1.5">Password</label>
              <input
                type="password"
                placeholder="Masukkan password"
                value={loginPassword}
                onChange={(e) => setLoginPassword(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleLogin()}
                className={inputClass}
              />
            </div>

            <div className="flex items-center space-x-2 pt-1">
              <input
                type="checkbox"
                id="adminCheck"
                checked={isAdmin}
                onChange={(e) => setIsAdmin(e.target.checked)}
                className="w-4 h-4 rounded border-gray-300"
                style={{ accentColor: UI_COLORS.primary }}
              />
              <label htmlFor="adminCheck" className="text-[11px] text-gray-500">
                Login sebagai Admin
              </label>
            </div>

            <button
              onClick={handleLogin}
              disabled={isLoading}
              className={buttonPrimaryClass}
              style={{
                background: `linear-gradient(90deg, ${UI_COLORS.primary} 0%, ${UI_COLORS.primaryDark} 100%)`,
              }}
            >
              {isLoading ? 'Masuk...' : 'Masuk'}
            </button>
          </div>

          <div className="text-center mt-5">
            <button
              onClick={() => setCurrentPage('signup')}
              className="text-xs text-[#00C58E] font-medium hover:underline"
            >
              Belum punya akun? Daftar
            </button>
          </div>
        </div>
      </div>
    );
  }

  if (currentPage === 'healthlog') {
    return (
      <div className="min-h-screen bg-gray-50 p-6 flex items-center justify-center">
        <div className="max-w-2xl w-full">
          <div className="bg-white rounded-3xl shadow-lg p-8 relative">
            <button
              onClick={() => setCurrentPage('chat')}
              className="absolute top-6 right-6 text-gray-400 hover:text-gray-600 transition-colors"
            >
              <X size={24} />
            </button>

            <div className="text-center mb-8">
              <div
                className="w-20 h-20 mx-auto mb-5 rounded-2xl flex items-center justify-center"
                style={{ background: 'linear-gradient(135deg, #4FD1C5 0%, #38B2AC 100%)' }}
              >
                <Activity className="text-white" size={32} />
              </div>
              <h2 className="text-2xl font-black mb-2 seva-title" style={{ color: '#38B2AC' }}>
                Health Log
              </h2>
              <p className="text-gray-600 text-sm">
                Isi data kesehatan Anda untuk analisis SEVA yang lebih akurat.
              </p>
              {todayHealthLog && (
                <p className="text-xs font-semibold mt-3" style={{ color: '#38B2AC' }}>
                  ✓ Data hari ini sudah tersimpan
                </p>
              )}
            </div>

            <div className="space-y-4">
              {healthIndicators.map((indicator) => (
                <div key={indicator.id}>
                  <label className="block text-gray-700 mb-1.5 font-semibold text-xs">
                    {indicator.label}
                  </label>
                  <input
                    type={indicator.type}
                    placeholder={indicator.placeholder}
                    value={healthData[indicator.id] || ''}
                    onChange={(e) =>
                      setHealthData((prev: any) => ({ ...prev, [indicator.id]: e.target.value }))
                    }
                    className="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl focus:outline-none focus:border-teal-400 transition-colors text-sm"
                  />
                </div>
              ))}
            </div>

            <button
              onClick={handleSubmitHealthLog}
              disabled={isLoading}
              className="w-full py-3.5 text-white text-sm font-bold rounded-2xl shadow-md hover:shadow-lg transition-all mt-7 disabled:opacity-50"
              style={{ background: 'linear-gradient(135deg, #4FD1C5 0%, #38B2AC 100%)' }}
            >
              {isLoading ? 'Menganalisis...' : 'Simpan & Analisis Kesehatan'}
            </button>

            <button
              onClick={() => {
                fetchHealthHistory();
                setCurrentPage('history');
              }}
              className="w-full py-3.5 text-white text-sm font-bold rounded-2xl shadow-md hover:shadow-lg transition-all mt-3"
              style={{ background: 'linear-gradient(135deg, #3B82F6 0%, #2563EB 100%)' }}
            >
              <Calendar className="inline mr-2" size={18} />
              Lihat Riwayat Kesehatan
            </button>

            {isAdmin && (
              <button
                onClick={() => setCurrentPage('admin')}
                className="w-full py-3.5 bg-gray-700 text-white text-sm font-bold rounded-2xl shadow-md hover:bg-gray-800 transition-all mt-3"
              >
                Kelola Indikator (Admin)
              </button>
            )}
          </div>
        </div>
      </div>
    );
  }

  if (currentPage === 'history') {
    return (
      <div className="min-h-screen bg-gray-50 p-6 flex items-center justify-center">
        <div className="max-w-4xl w-full">
          <div className="bg-white rounded-3xl shadow-lg p-8">
            <div className="flex justify-between items-center mb-6">
              <h2 className="text-2xl font-black seva-title" style={{ color: '#38B2AC' }}>
                Riwayat Kesehatan
              </h2>
              <button
                onClick={() => setCurrentPage('healthlog')}
                className="text-gray-600 hover:text-gray-800 transition-colors"
              >
                <X size={22} />
              </button>
            </div>

            {healthHistory.length === 0 ? (
              <p className="text-center text-gray-500 py-10 text-sm">Belum ada riwayat kesehatan.</p>
            ) : (
              <div className="space-y-4">
                {healthHistory.map((log: any, idx: number) => {
                  const dateObj = log.created_at ? new Date(log.created_at) : null;

                  return (
                    <div
                      key={idx}
                      className="bg-gray-50 rounded-2xl p-5 border-l-4"
                      style={{ borderColor: '#4FD1C5' }}
                    >
                      <div className="flex justify-between items-start mb-3">
                        <h3 className="font-bold text-gray-800 text-lg">
                          {dateObj
                            ? dateObj.toLocaleDateString('id-ID', {
                                weekday: 'long',
                                year: 'numeric',
                                month: 'long',
                                day: 'numeric',
                              })
                            : '-'}
                        </h3>
                        <span className="text-sm text-gray-500 font-medium">
                          {dateObj ? dateObj.toLocaleTimeString('id-ID') : ''}
                        </span>
                      </div>

                      <div className="grid grid-cols-2 md:grid-cols-3 gap-3 text-xs">
                        <div>
                          <span className="text-gray-600 font-medium">Langkah:</span>{' '}
                          <span className="font-bold" style={{ color: '#38B2AC' }}>
                            {log.steps}
                          </span>
                        </div>
                        <div>
                          <span className="text-gray-600 font-medium">Detak:</span>{' '}
                          <span className="font-bold" style={{ color: '#38B2AC' }}>
                            {log.heart_rate} bpm
                          </span>
                        </div>
                        <div>
                          <span className="text-gray-600 font-medium">TD:</span>{' '}
                          <span className="font-bold" style={{ color: '#38B2AC' }}>
                            {log.blood_pressure}
                          </span>
                        </div>
                        <div>
                          <span className="text-gray-600 font-medium">Berat:</span>{' '}
                          <span className="font-bold" style={{ color: '#38B2AC' }}>
                            {log.data?.weight} kg
                          </span>
                        </div>
                        <div>
                          <span className="text-gray-600 font-medium">Tinggi:</span>{' '}
                          <span className="font-bold" style={{ color: '#38B2AC' }}>
                            {log.data?.height} cm
                          </span>
                        </div>
                        <div>
                          <span className="text-gray-600 font-medium">Gula:</span>{' '}
                          <span className="font-bold" style={{ color: '#38B2AC' }}>
                            {log.data?.blood_sugar} mg/dL
                          </span>
                        </div>
                      </div>

                      {log.health_score !== undefined && (
                        <div className="mt-3 pt-3 border-t border-gray-200 text-xs">
                          <span className="text-gray-600 font-medium">Health Score:</span>{' '}
                          <span className="font-black text-base" style={{ color: '#38B2AC' }}>
                            {log.health_score}
                          </span>
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      </div>
    );
  }

  if (currentPage === 'analysis') {
    const dailyPlan: string[] = (() => {
      if (!analysisResult) return [];
      const dp: any = (analysisResult as any).daily_plan;
      if (Array.isArray(dp)) return dp;
      if (typeof dp === 'string') return dp.split('\n').filter(Boolean);
      return [];
    })();

    return (
      <div className="min-h-screen bg-gray-50 p-6 flex items-center justify-center">
        <div className="max-w-2xl w-full">
          <div className="bg-white rounded-3xl shadow-lg p-8">
            <div className="text-center mb-8">
              <div
                className="w-20 h-20 mx-auto mb-5 rounded-2xl flex items-center justify-center"
                style={{ background: 'linear-gradient(135deg, #10B981 0%, #059669 100%)' }}
              >
                <span className="text-3xl">📊</span>
              </div>
              <h2 className="text-2xl font-black seva-title mb-2" style={{ color: '#38B2AC' }}>
                Hasil Analisis Kesehatan
              </h2>
              <p className="text-gray-600 text-sm">
                Ringkasan kondisi kesehatan berdasarkan data hari ini.
              </p>
            </div>

            {analysisResult ? (
              <div className="space-y-5 text-sm">
                <div
                  className="rounded-2xl p-5 border-l-4"
                  style={{
                    background: 'linear-gradient(135deg, #E0F2FE 0%, #BAE6FD 100%)',
                    borderColor: '#4FD1C5',
                  }}
                >
                  <h3 className="font-bold text-gray-800 mb-2 text-sm">Skor & Level Risiko</h3>
                  <p className="text-3xl font-black" style={{ color: '#38B2AC' }}>
                    {analysisResult.risk_score} — {analysisResult.risk_level}
                  </p>
                </div>

                <div className="bg-yellow-50 border-l-4 border-yellow-400 p-5 rounded-2xl">
                  <h4 className="font-bold text-gray-800 mb-2 flex items-center text-sm">
                    <span className="text-lg mr-2">💡</span> Ringkasan
                  </h4>
                  <p className="text-xs text-gray-700 leading-relaxed whitespace-pre-line">
                    {analysisResult.summary}
                  </p>
                </div>

                <div className="bg-blue-50 border-l-4 border-blue-400 p-5 rounded-2xl">
                  <h4 className="font-bold text-gray-800 mb-2 flex items-center text-sm">
                    <span className="text-lg mr-2">⚠️</span> Faktor Risiko
                  </h4>
                  <p className="text-xs text-gray-700 leading-relaxed whitespace-pre-line">
                    {analysisResult.factors}
                  </p>
                </div>

                {dailyPlan.length > 0 && (
                  <div className="bg-emerald-50 border-l-4 border-emerald-500 p-5 rounded-2xl">
                    <h4 className="font-bold text-gray-800 mb-2 flex items-center text-sm">
                      <span className="text-lg mr-2">🗓️</span> Rencana Preventif Harian SEVA
                    </h4>
                    <ul className="text-xs text-gray-700 space-y-1.5 list-disc list-inside">
                      {dailyPlan.map((tip, idx) => (
                        <li key={idx}>{tip}</li>
                      ))}
                    </ul>
                  </div>
                )}

                {analysisResult.recommendations && (
                  <div className="bg-green-50 border-l-4 border-green-400 p-5 rounded-2xl">
                    <h4 className="font-bold text-gray-800 mb-2 flex items-center text-sm">
                      <span className="text-lg mr-2">✅</span> Rekomendasi Tambahan
                    </h4>
                    <p className="text-xs text-gray-700 leading-relaxed whitespace-pre-line">
                      {analysisResult.recommendations}
                    </p>
                  </div>
                )}
              </div>
            ) : (
              <p className="text-center text-gray-500 py-10 text-sm">Tidak ada data analisis.</p>
            )}

            <button
              onClick={() => {
                const analysisMessage = `Berdasarkan analisis hari ini:\n\n- Skor Risiko: ${
                  analysisResult?.risk_score || '-'
                }\n- Level Risiko: ${
                  analysisResult?.risk_level || '-'
                }\n\nRingkasan:\n${
                  analysisResult?.summary || 'Tidak tersedia'
                }\n\nSilakan tanyakan apa pun terkait hasil ini.`;
                setChatMessages([{ sender: 'seva', text: analysisMessage }]);
                setCurrentPage('chat');
              }}
              className="w-full py-3.5 text-white text-sm font-bold rounded-2xl shadow-md hover:shadow-lg transition-all mt-8"
              style={{ background: 'linear-gradient(135deg, #4FD1C5 0%, #38B2AC 100%)' }}
            >
              Lanjut Chat dengan SEVA
            </button>

            <button
              onClick={() => setCurrentPage('healthlog')}
              className="w-full py-3.5 bg-gray-600 text-white text-sm font-bold rounded-2xl shadow-md hover:bg-gray-700 transition-all mt-3"
            >
              Kembali ke Health Log
            </button>
          </div>
        </div>
      </div>
    );
  }

  if (currentPage === 'chat') {
    return (
      <div className="min-h-screen bg-gray-50 flex flex-col">
        <header className="bg-white border-b border-gray-200">
          <div className="max-w-5xl mx-auto flex justify-between items-center px-6 py-3">
            <div className="flex items-center space-x-3">
              <div className="w-9 h-9 rounded-full flex items-center justify-center" style={{ backgroundColor: UI_COLORS.primary }}>
                <img src={SevaMascot} alt="SEVA" className="w-7 h-7" />
              </div>
              <div>
                <h3 className="text-sm font-semibold text-gray-800">SEVA</h3>
                <p className="text-[11px] text-gray-400">Sehat Virtual Asisten</p>
              </div>
            </div>
            <button
              onClick={() => setIsMenuOpen(true)}
              className="p-2 rounded-lg hover:bg-gray-100 transition-colors"
            >
              <Menu size={18} className="text-gray-600" />
            </button>
          </div>
        </header>

        <div className="flex-1 overflow-y-auto p-4 max-w-4xl w-full mx-auto">
          <div className="space-y-3">
            {chatMessages.map((msg, index) => (
              <div
                className={`max-w-xs md:max-w-md px-4 py-3 rounded-2xl text-xs leading-relaxed shadow-sm ${
                  msg.sender === 'user'
                    ? 'ml-auto text-white'
                    : 'mr-auto bg-[#F6F6F6] text-gray-700'
                }`}
                style={
                  msg.sender === 'user'
                    ? {
                        background: `linear-gradient(90deg, ${UI_COLORS.primary} 0%, ${UI_COLORS.primaryDark} 100%)`,
                      }
                    : {}
                }
              >
                {msg.text}
              </div>
            ))}
            {isLoading && (
              <div className="flex justify-start">
                <div className="bg-white shadow-md rounded-3xl rounded-bl-md px-5 py-4">
                  <div className="flex space-x-2">
                    <div
                      className="w-2 h-2 rounded-full animate-bounce"
                      style={{ backgroundColor: '#38B2AC' }}
                    />
                    <div
                      className="w-2 h-2 rounded-full animate-bounce"
                      style={{ backgroundColor: '#38B2AC', animationDelay: '0.1s' }}
                    />
                    <div
                      className="w-2 h-2 rounded-full animate-bounce"
                      style={{ backgroundColor: '#38B2AC', animationDelay: '0.2s' }}
                    />
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>

        <div className="bg-white border-t border-gray-200 p-4">
          <div className="max-w-4xl mx-auto flex items-center space-x-3">
            <input
              type="text"
              value={currentMessage}
              onChange={(e) => setCurrentMessage(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleSendMessage()}
              placeholder="Ketik pesan Anda..."
              disabled={isLoading}
              className="flex-1 px-4 py-3 bg-gray-50 border border-gray-200 rounded-full focus:outline-none focus:border-teal-400 disabled:bg-gray-100 transition-colors text-xs font-medium"
            />
            <button
              onClick={handleSendMessage}
              disabled={isLoading || !currentMessage.trim()}
              className="p-3 text-white rounded-full shadow-lg hover:shadow-xl transition-all disabled:opacity-50"
              style={{ background: 'linear-gradient(135deg, #4FD1C5 0%, #38B2AC 100%)' }}
            >
              <Send size={18} />
            </button>
          </div>
        </div>

        {isMenuOpen && (
          <div className="fixed inset-0 bg-black bg-opacity-40 z-50" onClick={() => setIsMenuOpen(false)}>
            <div
              className="absolute right-0 top-0 bottom-0 w-72 bg-white shadow-2xl p-6"
              onClick={(e) => e.stopPropagation()}
            >
              <div className="flex justify-between items-center mb-6">
                <h3 className="text-xl font-black seva-title" style={{ color: '#38B2AC' }}>
                  Menu
                </h3>
                <button
                  onClick={() => setIsMenuOpen(false)}
                  className="text-gray-600 hover:text-gray-800"
                >
                  <X size={22} />
                </button>
              </div>
              <nav className="space-y-2 text-sm">
                <button
                  onClick={() => {
                    setCurrentPage('healthlog');
                    setIsMenuOpen(false);
                  }}
                  className="w-full text-left px-4 py-3 rounded-2xl hover:bg-gray-100 flex items-center space-x-3 font-semibold text-gray-700 transition-colors"
                >
                  <Activity size={18} />
                  <span>Health Log</span>
                </button>
                <button
                  onClick={() => {
                    fetchHealthHistory();
                    setCurrentPage('history');
                    setIsMenuOpen(false);
                  }}
                  className="w-full text-left px-4 py-3 rounded-2xl hover:bg-gray-100 flex items-center space-x-3 font-semibold text-gray-700 transition-colors"
                >
                  <Calendar size={18} />
                  <span>Riwayat Kesehatan</span>
                </button>
                <button
                  onClick={() => {
                    setCurrentPage('chat');

                    loadChatHistory();
                    setIsMenuOpen(false);
                  }}
                  className="w-full py-4 bg-gray-700 text-white text-lg font-bold rounded-2xl shadow-md hover:bg-gray-800 transition-all mt-4"
                >
                  <FileText className="inline mr-2" size={22} />
                  Riwayat Chat
                </button>
                {isAdmin && (
                  <>
                    <button
                      onClick={() => {
                        setCurrentPage('admin');
                        setIsMenuOpen(false);
                      }}
                      className="w-full text-left px-5 py-4 rounded-2xl hover:bg-teal-50 flex items-center space-x-3 font-semibold transition-colors"
                      style={{ color: '#38B2AC' }}
                    >
                      <TrendingUp size={22} />
                      <span>Admin Panel</span>
                    </button>

                    <button
                      onClick={() => {
                        setCurrentPage('knowledge');
                        setIsMenuOpen(false);
                      }}
                      className="w-full text-left px-5 py-4 rounded-2xl hover:bg-teal-50 flex items-center space-x-3 font-semibold transition-colors"
                      style={{ color: '#38B2AC' }}
                    >
                      <FileText size={22} />
                      <span>Knowledge AI</span>
                    </button>
                  </>
                )}
                <button
                  onClick={() => {
                    handleLogout();
                    setIsMenuOpen(false);
                  }}
                  className="w-full text-left px-4 py-3 rounded-2xl hover:bg-red-50 text-red-600 flex items-center space-x-3 font-semibold transition-colors"
                >
                  <LogOut size={18} />
                  <span>Logout</span>
                </button>
              </nav>
            </div>
          </div>
        )}
      </div>
    );
  }

  if (currentPage === 'knowledge') {
    return (
      <div className="min-h-screen bg-gray-50 p-6">
        <div className="max-w-4xl mx-auto">
          <div className="bg-white rounded-3xl shadow-lg p-8">
            <div className="flex justify-between items-center mb-8">
              <h2 className="text-3xl font-black" style={{ color: '#38B2AC' }}>
                Knowledge SEVA
              </h2>
              <button
                onClick={() => setCurrentPage('chat')}
                className="text-gray-600 hover:text-gray-800 transition-colors"
              >
                <X size={28} />
              </button>
            </div>

            {/* Form Upload */}
            <div className="rounded-2xl p-6 mb-8" style={{ background: 'linear-gradient(135deg, #E0F2FE 0%, #BAE6FD 100%)' }}>
              <h3 className="font-bold mb-4 text-lg text-gray-800">
                Tambah Knowledge Baru
              </h3>

              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-semibold text-gray-700 mb-1">
                    Judul
                  </label>
                  <input
                    type="text"
                    value={knowledgeTitle}
                    onChange={(e) => setKnowledgeTitle(e.target.value)}
                    placeholder="Contoh: Panduan tidur sehat Kemenkes"
                    className="w-full px-4 py-3 bg-white border-2 border-gray-200 rounded-xl focus:outline-none focus:border-teal-400"
                  />
                </div>

                <div>
                  <label className="block text-sm font-semibold text-gray-700 mb-1">
                    Tags (opsional)
                  </label>
                  <input
                    type="text"
                    value={knowledgeTags}
                    onChange={(e) => setKnowledgeTags(e.target.value)}
                    placeholder="misal: tidur, stress, gaya hidup"
                    className="w-full px-4 py-3 bg-white border-2 border-gray-200 rounded-xl focus:outline-none focus:border-teal-400"
                  />
                  <p className="text-xs text-gray-500 mt-1">
                    Pisahkan dengan koma. Contoh: &quot;tidur, jantung, olahraga&quot;
                  </p>
                </div>

                <div>
                  <label className="block text-sm font-semibold text-gray-700 mb-1">
                    Jenis Sumber
                  </label>
                  <div className="flex gap-3">
                    {['text', 'url', 'file'].map((type) => (
                      <button
                        key={type}
                        type="button"
                        onClick={() => setKnowledgeSourceType(type)}
                        className={`px-4 py-2 rounded-xl text-sm font-semibold border-2 transition-colors ${
                          knowledgeSourceType === type
                            ? 'border-teal-500 text-teal-600 bg-teal-50'
                            : 'border-gray-200 text-gray-600 bg-white'
                        }`}
                      >
                        {type === 'text' && 'Teks'}
                        {type === 'url' && 'URL'}
                        {type === 'file' && 'File PDF'}
                      </button>
                    ))}
                  </div>
                </div>

                {knowledgeSourceType === 'text' && (
                  <div>
                    <label className="block text-sm font-semibold text-gray-700 mb-1">
                      Isi Teks
                    </label>
                    <textarea
                      value={knowledgeContent}
                      onChange={(e) => setKnowledgeContent(e.target.value)}
                      rows={5}
                      placeholder="Paste teks artikel, ringkasan jurnal, atau panduan kesehatan di sini..."
                      className="w-full px-4 py-3 bg-white border-2 border-gray-200 rounded-xl focus:outline-none focus:border-teal-400"
                    />
                  </div>
                )}

                {knowledgeSourceType === 'url' && (
                  <div>
                    <label className="block text-sm font-semibold text-gray-700 mb-1">
                      URL Artikel / PDF
                    </label>
                    <input
                      type="text"
                      value={knowledgeUrl}
                      onChange={(e) => setKnowledgeUrl(e.target.value)}
                      placeholder="https://..."
                      className="w-full px-4 py-3 bg-white border-2 border-gray-200 rounded-xl focus:outline-none focus:border-teal-400"
                    />
                  </div>
                )}

                {knowledgeSourceType === 'file' && (
                  <div>
                    <label className="block text-sm font-semibold text-gray-700 mb-1">
                      Upload File PDF
                    </label>
                    <input
                      type="file"
                      accept="application/pdf"
                      onChange={(e) =>
                        setKnowledgeFile(e.target.files && e.target.files[0]
                          ? e.target.files[0]
                          : null)
                      }
                      className="w-full text-sm text-gray-600"
                    />
                  </div>
                )}

                <button
                  onClick={handleKnowledgeUpload}
                  disabled={isUploadingKnowledge}
                  className="mt-4 text-white px-8 py-3 rounded-2xl font-bold hover:shadow-lg transition-all disabled:opacity-50"
                  style={{ background: 'linear-gradient(135deg, #4FD1C5 0%, #38B2AC 100%)' }}
                >
                  {isUploadingKnowledge ? 'Mengupload...' : 'Upload Knowledge'}
                </button>
              </div>
            </div>

            {/* List Knowledge */}
            <div>
              <h3 className="font-bold mb-4 text-lg text-gray-800">
                Daftar Knowledge
              </h3>

              {knowledgeList.length === 0 ? (
                <p className="text-sm text-gray-500">
                  Belum ada knowledge yang di-upload.
                </p>
              ) : (
                <div className="space-y-3">
                  {knowledgeList.map((k) => (
                    <div
                      key={k.id}
                      className="bg-gray-50 border border-gray-200 rounded-2xl p-4"
                    >
                      <div className="flex justify-between items-start gap-4">
                        <div>
                          <p className="font-semibold text-gray-800">
                            {k.title}
                          </p>
                          <p className="text-xs text-gray-500 mt-1">
                            {k.type?.toUpperCase()} •{' '}
                            {k.created_at
                              ? new Date(k.created_at).toLocaleDateString('id-ID')
                              : ''}
                          </p>
                          {k.tags && (
                            <p className="text-xs text-teal-600 mt-1">
                              Tags: {k.tags}
                            </p>
                          )}
                          {k.url && (
                            <a
                              href={k.url}
                              target="_blank"
                              rel="noreferrer"
                              className="text-xs text-blue-600 mt-1 inline-block underline"
                            >
                              Buka sumber
                            </a>
                          )}
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    );
  }

  if (currentPage === 'admin') {
    return (
      <div className="min-h-screen bg-gray-50 p-6 flex items-center justify-center">
        <div className="max-w-4xl w-full">
          <div className="bg-white rounded-3xl shadow-lg p-8">
            <div className="flex justify-between items-center mb-6">
              <h2 className="text-2xl font-black seva-title" style={{ color: '#38B2AC' }}>
                Admin Panel - Indikator
              </h2>
              <button
                onClick={() => setCurrentPage('healthlog')}
                className="text-gray-600 hover:text-gray-800 transition-colors"
              >
                <X size={22} />
              </button>
            </div>

            <div
              className="rounded-2xl p-5 mb-6"
              style={{ background: 'linear-gradient(135deg, #E0F2FE 0%, #BAE6FD 100%)' }}
            >
              <h3 className="font-bold mb-4 text-sm text-gray-800">Tambah Indikator Baru</h3>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                <input
                  type="text"
                  placeholder="Label (contoh: Tekanan Darah)"
                  value={newLabel}
                  onChange={(e) => setNewLabel(e.target.value)}
                  className="px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:outline-none focus:border-teal-400 text-xs font-medium"
                />
                <select
                  value={newType}
                  onChange={(e) => setNewType(e.target.value as any)}
                  className="px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:outline-none focus:border-teal-400 text-xs font-medium"
                >
                  <option value="text">Text</option>
                  <option value="number">Number</option>
                </select>
                <input
                  type="text"
                  placeholder="Placeholder"
                  value={newPlaceholder}
                  onChange={(e) => setNewPlaceholder(e.target.value)}
                  className="px-4 py-2.5 bg-white border border-gray-200 rounded-xl focus:outline-none focus:border-teal-400 text-xs font-medium"
                />
              </div>
              <button
                onClick={() => {
                  if (!newLabel) {
                    alert('Label harus diisi!');
                    return;
                  }
                  const newId = `custom_${Date.now()}`;
                  setHealthIndicators((prev) => [
                    ...prev,
                    {
                      id: newId,
                      label: newLabel,
                      type: newType,
                      placeholder: newPlaceholder,
                      key: newId,
                    },
                  ]);
                  setNewLabel('');
                  setNewType('text');
                  setNewPlaceholder('');
                }}
                className="mt-4 text-white px-6 py-3 rounded-2xl text-xs font-bold hover:shadow-lg transition-all flex items-center space-x-2"
                style={{ background: 'linear-gradient(135deg, #4FD1C5 0%, #38B2AC 100%)' }}
              >
                <Plus size={18} />
                <span>Tambah Indikator</span>
              </button>
            </div>

            <div className="space-y-3 text-sm">
              <h3 className="font-bold mb-2 text-gray-800 text-sm">Daftar Indikator Kesehatan</h3>
              {healthIndicators.map((indicator) => (
                <div
                  key={indicator.id}
                  className="bg-gray-50 rounded-2xl p-4 flex justify-between items-center border border-gray-100"
                >
                  <div>
                    <p className="font-bold text-gray-800 text-sm">{indicator.label}</p>
                    <p className="text-[11px] text-gray-600 font-medium mt-1">
                      Type: {indicator.type} • Placeholder: {indicator.placeholder}
                    </p>
                  </div>
                  <button
                    onClick={() => {
                      if (window.confirm(`Hapus indikator "${indicator.label}"?`)) {
                        setHealthIndicators((prev) =>
                          prev.filter((i) => i.id !== indicator.id),
                        );
                      }
                    }}
                    className="text-red-500 hover:bg-red-50 p-2 rounded-xl transition-colors"
                  >
                    <Trash2 size={18} />
                  </button>
                </div>
              ))}
            </div>

            <button
              onClick={() => setCurrentPage('healthlog')}
              className="w-full py-3.5 bg-gray-700 text-white text-sm font-bold rounded-2xl shadow-md hover:bg-gray-800 transition-all mt-6"
            >
              Kembali ke Health Log
            </button>
          </div>
        </div>
      </div>
    );
  }

  return null;
};

export default SevaWebsite;