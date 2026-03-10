import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Separator } from '@/components/ui/separator';

import { 
  Search, 
  TrendingUp, 
  Clock, 
  CheckCircle, 
  AlertCircle, 
  Play, 
  BarChart3,
  Target,
  List,
  ArrowRight,
  Sparkles,
  Zap
} from 'lucide-react';
import { api } from '../api/client';
import { Loading } from '../components/Loading';
import { cn } from '@/lib/utils';

interface SearchStats {
  total_searches: number;
  today_searches: number;
  month_searches: number;
  pending_searches: number;
}

interface SearchSession {
  id: string;
  session_type: string;
  total_keywords: number;
  processed_keywords: number;
  status: string;
  created_at: string;
}

const Dashboard: React.FC = () => {
  const navigate = useNavigate();
  const [stats, setStats] = useState<SearchStats | null>(null);
  const [recentSessions, setRecentSessions] = useState<SearchSession[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadDashboardData();
    const interval = setInterval(loadDashboardData, 30000);
    return () => clearInterval(interval);
  }, []);

  const loadDashboardData = async () => {
    try {
      const statsData = await api.getSearchStats();
      setStats(statsData);
      
      const sessionsData = await api.getRecentSessions();
      setRecentSessions(sessionsData || []);
    } catch (error) {
      console.error('Failed to load dashboard data:', error);
    } finally {
      setLoading(false);
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'completed': return 'bg-emerald-500/10 text-emerald-600 border-emerald-200';
      case 'running': return 'bg-blue-500/10 text-blue-600 border-blue-200';
      case 'failed': return 'bg-red-500/10 text-red-600 border-red-200';
      default: return 'bg-amber-500/10 text-amber-600 border-amber-200';
    }
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'completed': return <CheckCircle className="h-3.5 w-3.5 text-emerald-600" />;
      case 'running': return <Zap className="h-3.5 w-3.5 text-blue-600" />;
      case 'failed': return <AlertCircle className="h-3.5 w-3.5 text-red-600" />;
      default: return <Clock className="h-3.5 w-3.5 text-amber-600" />;
    }
  };

  const statCards = [
    {
      title: '総検索回数',
      value: stats?.total_searches || 0,
      icon: Search,
      trend: '+12%',
      color: 'from-violet-500 to-purple-600',
      bgColor: 'bg-violet-500/10',
    },
    {
      title: '本日の検索',
      value: stats?.today_searches || 0,
      icon: TrendingUp,
      trend: '+8%',
      color: 'from-emerald-500 to-teal-600',
      bgColor: 'bg-emerald-500/10',
    },
    {
      title: '今月',
      value: stats?.month_searches || 0,
      icon: Clock,
      trend: '+23%',
      color: 'from-amber-500 to-orange-600',
      bgColor: 'bg-amber-500/10',
    },
    {
      title: '待機中',
      value: stats?.pending_searches || 0,
      icon: Play,
      trend: '-5%',
      color: 'from-cyan-500 to-blue-600',
      bgColor: 'bg-cyan-500/10',
    },
  ];

  if (loading) {
    return <Loading message="ダッシュボードを読み込み中..." />;
  }

  return (
    <div className="space-y-8 animate-fade-in">
      {/* Header */}
      <div className="flex flex-col gap-6 lg:flex-row lg:items-center lg:justify-between">
        <div className="space-y-2">
          <div className="flex items-center gap-2">
            <Sparkles className="h-5 w-5 text-primary" />
            <span className="text-sm font-medium text-muted-foreground">概要</span>
          </div>
          <h1 className="text-4xl font-bold tracking-tight">ダッシュボード</h1>
          <p className="text-lg text-muted-foreground">
            キーワードのパフォーマンスと検索順位を追跡
          </p>
        </div>
        <Button 
          onClick={() => navigate('/keyword-groups')} 
          className="btn-gradient group h-11 px-6 shadow-lg shadow-primary/25"
        >
          <Target className="mr-2 h-4 w-4" />
          キーワードを管理
          <ArrowRight className="ml-2 h-4 w-4 transition-transform group-hover:translate-x-1" />
        </Button>
      </div>

      {/* Stats Grid */}
      <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-4 stagger-children">
        {statCards.map((card, index) => (
          <Card 
            key={index} 
            className="group card-modern hover-lift cursor-pointer overflow-hidden"
            onClick={() => navigate('/keywords')}
          >
            <CardContent className="p-6">
              <div className="flex items-start justify-between">
                <div className="space-y-3">
                  <div className={cn("flex h-12 w-12 items-center justify-center rounded-xl bg-gradient-to-br shadow-lg", card.color)}>
                    <card.icon className="h-6 w-6 text-white" />
                  </div>
                  <div>
                    <p className="text-sm font-medium text-muted-foreground">{card.title}</p>
                    <p className="text-3xl font-bold tracking-tight">{card.value.toLocaleString()}</p>
                  </div>
                </div>
                <Badge 
                  variant="secondary" 
                  className={cn(
                    "font-medium",
                    card.trend.startsWith('+') ? "text-emerald-600" : "text-amber-600"
                  )}
                >
                  {card.trend}
                </Badge>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Main Content */}
      <div className="grid gap-6 lg:grid-cols-7">
        {/* Recent Sessions */}
        <Card className="lg:col-span-4 card-modern">
          <CardHeader className="pb-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <BarChart3 className="h-5 w-5 text-primary" />
                <CardTitle>最近の検索セッション</CardTitle>
              </div>
              <Badge variant="outline" className="font-medium">
                <div className="mr-1.5 h-1.5 w-1.5 animate-pulse rounded-full bg-emerald-500" />
                ライブ
              </Badge>
            </div>
          </CardHeader>
          <CardContent>
            {recentSessions.length === 0 ? (
              <div className="flex flex-col items-center justify-center rounded-xl border-2 border-dashed border-border/50 py-16 text-center">
                <div className="flex h-20 w-20 items-center justify-center rounded-full bg-muted">
                  <Search className="h-10 w-10 text-muted-foreground/50" />
                </div>
                <h3 className="mt-6 text-lg font-semibold">検索セッションはまだありません</h3>
                <p className="mt-2 max-w-sm text-muted-foreground">
                  検索セッションを実行して順位を確認してください
                </p>
              </div>
            ) : (
              <div className="space-y-4">
                {recentSessions.map((session) => (
                  <Card 
                    key={session.id} 
                    className={cn(
                      "group border transition-all duration-300",
                      "hover:border-primary/30 hover:shadow-md"
                    )}
                  >
                    <CardContent className="p-4">
                      <div className="flex items-center justify-between mb-3">
                        <div className="flex items-center gap-3">
                          <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-muted">
                            {getStatusIcon(session.status)}
                          </div>
                          <div>
                            <p className="font-semibold capitalize">{session.session_type} セッション</p>
                            <p className="text-xs text-muted-foreground">
                              {new Date(session.created_at).toLocaleString()}
                            </p>
                          </div>
                        </div>
                        <Badge 
                          variant="outline" 
                          className={cn("font-medium", getStatusColor(session.status))}
                        >
                          {session.status}
                        </Badge>
                      </div>
                      
                        <div className="space-y-2">
                          <Progress 
                            value={(session.processed_keywords / session.total_keywords) * 100}
                            className="h-2"
                          />
                          <div className="flex items-center justify-between text-sm">
                            <span className="text-muted-foreground">
                              {session.processed_keywords} / {session.total_keywords} キーワード
                            </span>
                            <span className="font-medium text-primary">
                              {Math.round((session.processed_keywords / session.total_keywords) * 100)}%
                            </span>
                          </div>
                        </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        {/* Quick Actions */}
        <Card className="lg:col-span-3 card-modern">
          <CardHeader>
            <div className="flex items-center gap-2">
              <Zap className="h-5 w-5 text-primary" />
              <CardTitle>クイックアクション</CardTitle>
            </div>
          </CardHeader>
          <CardContent className="space-y-4">
            <Button 
              variant="outline" 
              className="w-full justify-start h-auto py-4 px-4 group border-gradient hover:bg-muted/50"
              onClick={() => navigate('/keyword-groups')}
            
            >
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-gradient-to-br from-violet-500 to-purple-600 text-white shadow-md">
                <List className="h-5 w-5" />
              </div>
              <div className="ml-3 text-left">
                <p className="font-semibold">キーワードを管理</p>
                <p className="text-sm text-muted-foreground">キーワードグループを追加または編集</p>
              </div>
              <ArrowRight className="ml-auto h-4 w-4 text-muted-foreground transition-transform group-hover:translate-x-1" />
            </Button>

            <Button 
              variant="outline" 
              className="w-full justify-start h-auto py-4 px-4 group border-gradient hover:bg-muted/50"
              onClick={() => navigate('/keywords')}
            >
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-gradient-to-br from-emerald-500 to-teal-600 text-white shadow-md">
                <BarChart3 className="h-5 w-5" />
              </div>
              <div className="ml-3 text-left">
                <p className="font-semibold">順位を表示</p>
                <p className="text-sm text-muted-foreground">検索順位を確認</p>
              </div>
              <ArrowRight className="ml-auto h-4 w-4 text-muted-foreground transition-transform group-hover:translate-x-1" />
            </Button>

            <Separator className="my-2" />

            <div className="space-y-3">
              <h4 className="text-sm font-semibold text-muted-foreground">
                検索トラッキング状況
              </h4>
              
              <div className="space-y-3 rounded-xl bg-muted/50 p-4">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <div className="h-2 w-2 rounded-full bg-primary animate-pulse" />
                    <span className="text-sm">準備完了のキーワード</span>
                  </div>
                  <Badge variant="secondary" className="font-bold">{stats?.pending_searches || 0}</Badge>
                </div>
                
                <div className="flex items-center justify-between">
                  <span className="text-sm text-muted-foreground">本日の検索</span>
                  <span className="text-sm font-semibold">{stats?.today_searches || 0}</span>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};

export default Dashboard;