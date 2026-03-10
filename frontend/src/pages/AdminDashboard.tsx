import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { Button } from '@/components/ui/button';

const AdminDashboard: React.FC = () => {
  const adminUser = JSON.parse(localStorage.getItem('admin_user') || '{}');

  const handleLogout = () => {
    localStorage.removeItem('admin_token');
    localStorage.removeItem('admin_user');
    window.location.href = '/admin/login';
  };

  return (
    <div className="flex flex-col min-h-screen">
      <header className="sticky top-0 z-50 w-full border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
        <div className="container flex h-14 items-center">
          <div className="mr-4 flex">
            <span className="font-bold text-xl">Admin Dashboard</span>
          </div>
          <div className="flex flex-1 items-center justify-end space-x-4">
            {adminUser?.name || adminUser?.email && (
              <span className="text-sm text-muted-foreground">
                {adminUser?.name || adminUser?.email}
              </span>
            )}
            <Button variant="ghost" size="sm" onClick={handleLogout}>
              Logout
            </Button>
          </div>
        </div>
      </header>

      <main className="flex-1 container mx-auto py-6 px-4">
        <Routes>
          <Route path="/dashboard" element={<AdminOverview />} />
          <Route path="*" element={<Navigate to="/admin/dashboard" replace />} />
        </Routes>
      </main>
    </div>
  );
};

const AdminOverview: React.FC = () => {
  return (
    <div>
      <h1 className="text-3xl font-bold mb-4">Admin Overview</h1>
      <p>Admin dashboard features will be implemented here.</p>
    </div>
  );
};

export default AdminDashboard;