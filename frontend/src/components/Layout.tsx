import React from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { useAuth } from '../hooks/useAuth';
import { cn } from '@/lib/utils';
import { 
  LayoutDashboard, 
  Search, 
  FolderKanban, 
  Target, 
  LogOut,
  Sparkles
} from 'lucide-react';

const navItems = [
  { path: '/', label: 'ダッシュボード', icon: LayoutDashboard },
  { path: '/keywords', label: 'キーワード', icon: Search },
  { path: '/keyword-groups', label: 'グループ', icon: FolderKanban },
  { path: '/target-keywords', label: 'ターゲット', icon: Target },
];

const Layout: React.FC = () => {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  return (
    <div className="flex min-h-screen bg-gradient-to-br from-background via-background to-muted/30">
      {/* Sidebar */}
      <aside className="fixed left-0 top-0 z-40 h-screen w-64 bg-zinc-950 border-r border-zinc-800">
        {/* Logo */}
        <div className="flex h-16 items-center border-b border-zinc-800 px-6">
          <div className="flex items-center gap-2">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-gradient-to-br from-primary to-purple-600 text-white shadow-lg shadow-primary/30">
              <Sparkles className="h-4 w-4" />
            </div>
            <span className="text-lg font-bold text-white">RankTracker</span>
          </div>
        </div>

        {/* Navigation */}
        <nav className="flex-1 space-y-1 p-4">
          {navItems.map((item) => {
            const Icon = item.icon;
            const isActive = location.pathname === item.path;
            
            return (
              <button
                key={item.path}
                onClick={() => navigate(item.path)}
                className={cn(
                  "group flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-all duration-200",
                  isActive 
                    ? "bg-primary/20 text-white shadow-sm" 
                    : "text-zinc-400 hover:bg-zinc-800 hover:text-white"
                )}
              >
                <div className={cn(
                  "flex h-8 w-8 items-center justify-center rounded-md transition-all duration-200",
                  isActive 
                    ? "bg-primary text-white shadow-md shadow-primary/30" 
                    : "bg-muted group-hover:bg-background"
                )}>
                  <Icon className="h-4 w-4" />
                </div>
                <span>{item.label}</span>
                {isActive && (
                  <div className="ml-auto h-1.5 w-1.5 rounded-full bg-primary" />
                )}
              </button>
            );
          })}
        </nav>

        {/* User Section */}
        <div className="border-t border-zinc-800 p-4">
          <div className="flex items-center gap-3 rounded-xl bg-zinc-900/50 p-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-full bg-gradient-to-br from-primary to-purple-600 text-white font-semibold text-sm shadow-lg shadow-primary/20">
              {user?.name?.charAt(0) || 'U'}
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm font-medium text-white truncate">
                {user?.name || 'User'}
              </p>
              <p className="text-xs text-zinc-400 truncate">
                {user?.email || 'user@example.com'}
              </p>
            </div>
            <Button 
              variant="ghost" 
              size="icon" 
              className="h-8 w-8 text-zinc-400 hover:text-white hover:bg-zinc-800"
              onClick={handleLogout}
            >
              <LogOut className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <main className="flex-1 ml-64">
        <div className="container mx-auto max-w-7xl p-6 lg:p-8">
          <Outlet />
        </div>
      </main>
    </div>
  );
};

export default Layout;