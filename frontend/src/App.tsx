import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from './hooks/useAuth';
import Layout from './components/Layout';
import Login from './pages/Login';
import Register from './pages/Register';
import Dashboard from './pages/Dashboard';
import Keywords from './pages/Keywords';
import KeywordDetail from './pages/KeywordDetail';
import KeywordGroups from './pages/KeywordGroups';
import TargetKeywords from './pages/TargetKeywords';
import TargetKeywordDetail from './pages/TargetKeywordDetail';
import AdminLogin from './pages/AdminLogin';
import AdminDashboard from './pages/AdminDashboard';

function App() {
  return (
    <AuthProvider>
      <Router>
        <Routes>
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />
          <Route path="/admin/login" element={<AdminLogin />} />
          <Route path="/admin/*" element={<AdminDashboard />} />
          <Route path="/" element={<Layout />}>
            <Route index element={<Dashboard />} />
            <Route path="keywords" element={<Keywords />} />
            <Route path="keywords/:id" element={<KeywordDetail />} />
            <Route path="keyword-groups" element={<KeywordGroups />} />
            <Route path="target-keywords" element={<TargetKeywords />} />
            <Route path="target-keywords/:groupId" element={<TargetKeywords />} />
            <Route path="target-keywords/detail/:id" element={<TargetKeywordDetail />} />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Router>
    </AuthProvider>
  );
}

export default App;