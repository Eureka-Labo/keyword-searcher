import React, { useEffect, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { 
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Checkbox } from '@/components/ui/checkbox';
import { Separator } from '@/components/ui/separator';
import {
  Plus,
  Trash2,
  Edit,
  TrendingUp,
  Search,
  Globe,
  Gauge,
  RefreshCw,
  History,
  CheckCircle,
  XCircle,
  ChevronDown,
  ChevronUp,
  Clock
} from 'lucide-react';
import { api } from '../api/client';
import { Loading } from '../components/Loading';
import { cn } from '@/lib/utils';

const SEARCH_ENGINES = ['google', 'bing', 'yahoo'];

interface Variation {
  id: string;
  additional_keyword: string;
  combined_keyword: string;
  is_active: boolean;
  created_at: string;
}

interface KeywordGroup {
  id: string;
  base_keyword: string;
  search_engines: string[];
  target_position: number;
  search_volume?: number;
  last_volume_check?: string;
  is_active: boolean;
  variations: Variation[];
  created_at: string;
}

interface SearchAttempt {
  id: string;
  session_id: string;
  group_id?: string;
  keyword?: string;
  search_engine: string;
  attempted_at: string;
  success: boolean;
  error_message?: string;
  results_count: number;
}

interface SearchTrackingInfo {
  id: string;
  group_id?: string;
  keyword?: string;
  search_count: number;
  daily_search_count: number;
  monthly_search_count: number;
  last_searched_at?: string;
  next_search_at: string;
}

interface GroupSearchHistory {
  attempts: SearchAttempt[];
  tracking: SearchTrackingInfo[];
}

const KeywordGroups: React.FC = () => {
  const navigate = useNavigate();
  const [groups, setGroups] = useState<KeywordGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [openGroupDialog, setOpenGroupDialog] = useState(false);
  const [openVariationDialog, setOpenVariationDialog] = useState(false);
  const [selectedGroup, setSelectedGroup] = useState<KeywordGroup | null>(null);
  const [suggestions, setSuggestions] = useState<string[]>([]);
  const [suggestionLoading, setSuggestionLoading] = useState(false);
  
  const [baseKeyword, setBaseKeyword] = useState('');
  const [selectedEngines, setSelectedEngines] = useState<string[]>(['google']);
  const [targetPosition, setTargetPosition] = useState(1);
  const [additionalKeyword, setAdditionalKeyword] = useState('');
  const [editingGroup, setEditingGroup] = useState<KeywordGroup | null>(null);
  const [refreshingGroup, setRefreshingGroup] = useState<string | null>(null);
  const [expandedHistory, setExpandedHistory] = useState<string | null>(null);
  const [searchHistory, setSearchHistory] = useState<Record<string, GroupSearchHistory>>({});

  useEffect(() => {
    loadGroups();
  }, []);

  const loadGroups = async () => {
    try {
      const data = await api.getKeywordGroups();
      setGroups(data || []);
    } catch (error) {
      console.error('Failed to load groups:', error);
    } finally {
      setLoading(false);
    }
  };

  const fetchSuggestions = useCallback(async (keyword: string) => {
    if (!keyword || keyword.length < 2) {
      setSuggestions([]);
      return;
    }
    
    setSuggestionLoading(true);
    try {
      const data = await api.getSuggestions(keyword);
      setSuggestions(data.suggestions || []);
    } catch (error) {
      console.error('Failed to fetch suggestions:', error);
      setSuggestions([]);
    } finally {
      setSuggestionLoading(false);
    }
  }, []);

  const handleOpenGroupDialog = (group?: KeywordGroup) => {
    if (group) {
      setEditingGroup(group);
      setBaseKeyword(group.base_keyword);
      setSelectedEngines(group.search_engines);
      setTargetPosition(group.target_position);
    } else {
      setEditingGroup(null);
      setBaseKeyword('');
      setSelectedEngines(['google']);
      setTargetPosition(1);
    }
    setOpenGroupDialog(true);
  };

  const handleCloseGroupDialog = () => {
    setOpenGroupDialog(false);
    setEditingGroup(null);
    setBaseKeyword('');
    setSelectedEngines(['google']);
    setTargetPosition(1);
  };

  const handleSaveGroup = async () => {
    if (!baseKeyword) return;

    try {
      if (editingGroup) {
        await api.updateKeywordGroup(
          editingGroup.id,
          baseKeyword,
          selectedEngines,
          targetPosition,
          editingGroup.is_active
        );
      } else {
        await api.createKeywordGroup(baseKeyword, selectedEngines, targetPosition);
      }
      await loadGroups();
      handleCloseGroupDialog();
    } catch (error) {
      console.error('Failed to save group:', error);
    }
  };

  const handleDeleteGroup = async (id: string) => {
    if (!window.confirm('このグループを削除してもよろしいですか？')) return;

    try {
      await api.deleteKeywordGroup(id);
      await loadGroups();
    } catch (error) {
      console.error('Failed to delete group:', error);
    }
  };

  const handleOpenVariationDialog = (group: KeywordGroup) => {
    setSelectedGroup(group);
    setAdditionalKeyword('');
    setSuggestions([]);
    setOpenVariationDialog(true);
  };

  const handleCloseVariationDialog = () => {
    setOpenVariationDialog(false);
    setSelectedGroup(null);
    setAdditionalKeyword('');
    setSuggestions([]);
  };

  const handleAddVariation = async () => {
    if (!selectedGroup || !additionalKeyword) return;

    try {
      await api.addVariation(selectedGroup.id, additionalKeyword);
      await loadGroups();
      handleCloseVariationDialog();
    } catch (error) {
      console.error('Failed to add variation:', error);
    }
  };

  const handleDeleteVariation = async (groupId: string, variationId: string) => {
    if (!window.confirm('このバリエーションを削除してもよろしいですか？')) return;

    try {
      await api.deleteVariation(groupId, variationId);
      await loadGroups();
    } catch (error) {
      console.error('Failed to delete variation:', error);
    }
  };

  const handleRefreshVolume = async (groupId: string) => {
    setRefreshingGroup(groupId);
    try {
      await api.refreshSearchVolume(groupId);
      await loadGroups();
    } catch (error) {
      console.error('Failed to refresh volume:', error);
    } finally {
      setRefreshingGroup(null);
    }
  };

  const toggleSearchEngine = (engine: string) => {
    setSelectedEngines(prev =>
      prev.includes(engine)
        ? prev.filter(e => e !== engine)
        : [...prev, engine]
    );
  };

  const toggleHistory = async (groupId: string) => {
    if (expandedHistory === groupId) {
      setExpandedHistory(null);
      return;
    }
    setExpandedHistory(groupId);
    if (!searchHistory[groupId]) {
      try {
        const data = await api.getGroupSearchHistory(groupId);
        setSearchHistory(prev => ({ ...prev, [groupId]: data }));
      } catch (error) {
        console.error('Failed to load search history:', error);
      }
    }
  };

  const stats = [
    {
      title: 'ベースキーワード',
      value: groups.length,
      icon: Search,
      color: 'bg-blue-100 text-blue-600',
    },
    {
      title: 'バリエーション合計',
      value: groups.reduce((acc, g) => acc + (g.variations?.length || 0), 0),
      icon: TrendingUp,
      color: 'bg-green-100 text-green-600',
    },
    {
      title: '総検索ボリューム',
      value: groups.reduce((acc, g) => acc + (g.search_volume || 0), 0).toLocaleString(),
      icon: TrendingUp,
      color: 'bg-purple-100 text-purple-600',
    },
    {
      title: '検索エンジン',
      value: new Set(groups.flatMap(g => g.search_engines)).size,
      icon: Globe,
      color: 'bg-yellow-100 text-yellow-600',
    },
    {
      title: 'アクティブなグループ',
      value: groups.filter(g => g.is_active).length,
      icon: Gauge,
      color: 'bg-cyan-100 text-cyan-600',
    },
  ];

  if (loading) {
    return <Loading message="キーワードグループを読み込み中..." />;
  }

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold">キーワードグループ</h1>
          <p className="text-muted-foreground">
            スマートな自動補完候補でキーワードを管理
          </p>
        </div>
        <Button onClick={() => handleOpenGroupDialog()}>
          <Plus className="mr-2 h-4 w-4" />
          グループを作成
        </Button>
      </div>

      {/* Stats Cards */}
      <div className="grid gap-4 md:grid-cols-3 lg:grid-cols-5">
        {stats.map((stat, index) => (
          <Card key={index}>
            <CardContent className="p-4">
              <div className="flex items-center gap-3">
                <Avatar className={cn("h-12 w-12", stat.color)}>
                  <AvatarFallback className={cn("bg-transparent", stat.color)}>
                    <stat.icon className="h-5 w-5" />
                  </AvatarFallback>
                </Avatar>
                <div>
                  <p className="text-2xl font-bold">{stat.value}</p>
                  <p className="text-sm text-muted-foreground">{stat.title}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Groups List */}
      {groups.length === 0 ? (
        <Card className="text-center py-12">
          <CardContent>
            <Avatar className="h-20 w-20 mx-auto mb-4 bg-muted">
              <AvatarFallback className="bg-muted">
                <Search className="h-10 w-10 text-muted-foreground" />
              </AvatarFallback>
            </Avatar>
            <h2 className="text-xl font-semibold mb-2">キーワードグループがありません</h2>
            <p className="text-muted-foreground mb-4">
              キーワード順位の追跡を開始するには、最初のグループを作成してください
            </p>
            <Button onClick={() => handleOpenGroupDialog()}>
              <Plus className="mr-2 h-4 w-4" />
              最初のグループを作成
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-4">
          {groups.map((group) => (
            <Card key={group.id} className="overflow-hidden">
              <CardContent className="p-6">
                <div className="flex justify-between items-start">
                  <div className="flex-1">
                    <div className="flex items-center gap-3 mb-3">
                      <h3 className="text-xl font-semibold">{group.base_keyword}</h3>
                      <Badge 
                        className={cn(
                          group.is_active 
                            ? "bg-green-100 text-green-800 border-green-200" 
                            : "bg-gray-100 text-gray-800 border-gray-200"
                        )}
                      >
                        {group.is_active ? 'アクティブ' : '非アクティブ'}
                      </Badge>
                    </div>
                    
                    <div className="flex flex-wrap gap-2 mb-3">
                      {group.search_engines.map((engine) => (
                        <Badge key={engine} variant="outline" className="capitalize">
                          {engine}
                        </Badge>
                      ))}
                      <Badge variant="outline">目標: #{group.target_position}</Badge>
                      
                      {group.search_volume && (
                        <Badge variant="secondary">
                          {group.search_volume.toLocaleString()} 検索/月
                        </Badge>
                      )}
                    </div>

                    <div className="flex items-center gap-6 text-sm text-muted-foreground">
                      <span><strong>{group.variations?.length || 0}</strong> バリエーション</span>
                      {group.search_volume && group.last_volume_check && (
                        <span>ボリューム更新: {new Date(group.last_volume_check).toLocaleDateString()}</span>
                      )}
                      <span>作成日: {new Date(group.created_at).toLocaleDateString()}</span>
                    </div>
                  </div>

                  <div className="flex gap-1">
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => handleRefreshVolume(group.id)}
                      disabled={refreshingGroup === group.id}
                    >
                      <RefreshCw className={cn("h-4 w-4", refreshingGroup === group.id && "animate-spin")} />
                    </Button>
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => handleOpenGroupDialog(group)}
                    >
                      <Edit className="h-4 w-4" />
                    </Button>
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => handleDeleteGroup(group.id)}
                      className="text-red-600 hover:text-red-700 hover:bg-red-50"
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                </div>

                <Separator className="my-4" />

                {/* Variations Section */}
                <div>
                  <div className="flex justify-between items-center mb-4">
                    <h4 className="font-semibold">バリエーション ({group.variations?.length || 0})</h4>
                    <Button 
                      variant="outline" 
                      size="sm"
                      onClick={() => handleOpenVariationDialog(group)}
                    >
                      <Plus className="mr-1 h-3 w-3" />
                      バリエーションを追加
                    </Button>
                  </div>

                  {group.variations?.length === 0 ? (
                    <p className="text-center py-8 text-muted-foreground">
                      バリエーションはまだありません。「バリエーションを追加」をクリックして追跡を開始してください。
                    </p>
                  ) : (
                    <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
                      {group.variations?.map((variation) => (
                        <Card key={variation.id} className="border">
                          <CardContent className="p-3">
                            <div className="flex justify-between items-center">
                              <div>
                                <p className="font-medium">{variation.combined_keyword}</p>
                                <p className="text-xs text-muted-foreground">
                                  追加日: {new Date(variation.created_at).toLocaleDateString()}
                                </p>
                              </div>
                              <div className="flex gap-1">
                                <Button
                                  variant="ghost"
                                  size="icon"
                                  className="h-8 w-8"
                                  onClick={() => navigate(`/keyword-groups/${group.id}/variations/${variation.id}`)}
                                >
                                  <TrendingUp className="h-4 w-4" />
                                </Button>
                                <Button
                                  variant="ghost"
                                  size="icon"
                                  className="h-8 w-8 text-red-600 hover:text-red-700 hover:bg-red-50"
                                  onClick={() => handleDeleteVariation(group.id, variation.id)}
                                >
                                  <Trash2 className="h-4 w-4" />
                                </Button>
                              </div>
                            </div>
                          </CardContent>
                        </Card>
                      ))}
                    </div>
                  )}
                </div>

                <Separator className="my-4" />

                {/* Search History Section */}
                <div>
                  <Button
                    variant="ghost"
                    className="w-full flex justify-between items-center px-0 hover:bg-transparent"
                    onClick={() => toggleHistory(group.id)}
                  >
                    <div className="flex items-center gap-2">
                      <History className="h-4 w-4" />
                      <span className="font-semibold">検索履歴</span>
                    </div>
                    {expandedHistory === group.id ? (
                      <ChevronUp className="h-4 w-4" />
                    ) : (
                      <ChevronDown className="h-4 w-4" />
                    )}
                  </Button>

                  {expandedHistory === group.id && (
                    <div className="mt-3 space-y-4">
                      {/* Tracking Summary */}
                      {searchHistory[group.id]?.tracking?.length > 0 && (
                        <div className="grid gap-3 md:grid-cols-3">
                          {searchHistory[group.id].tracking.map((t) => (
                            <Card key={t.id} className="border bg-muted/30">
                              <CardContent className="p-3">
                                <p className="text-sm font-medium mb-1">{t.keyword}</p>
                                <div className="flex items-center gap-4 text-xs text-muted-foreground">
                                  <span>総検索: <strong className="text-foreground">{t.search_count}</strong></span>
                                  <span>本日: <strong className="text-foreground">{t.daily_search_count}</strong></span>
                                  <span>月間: <strong className="text-foreground">{t.monthly_search_count}</strong></span>
                                </div>
                                {t.last_searched_at && (
                                  <div className="flex items-center gap-1 mt-1 text-xs text-muted-foreground">
                                    <Clock className="h-3 w-3" />
                                    最終: {new Date(t.last_searched_at).toLocaleString('ja-JP')}
                                  </div>
                                )}
                              </CardContent>
                            </Card>
                          ))}
                        </div>
                      )}

                      {/* Recent Attempts */}
                      {searchHistory[group.id]?.attempts?.length > 0 ? (
                        <div className="rounded-md border">
                          <table className="w-full text-sm">
                            <thead>
                              <tr className="border-b bg-muted/50">
                                <th className="px-3 py-2 text-left font-medium">日時</th>
                                <th className="px-3 py-2 text-left font-medium">キーワード</th>
                                <th className="px-3 py-2 text-left font-medium">エンジン</th>
                                <th className="px-3 py-2 text-left font-medium">結果</th>
                                <th className="px-3 py-2 text-left font-medium">件数</th>
                              </tr>
                            </thead>
                            <tbody>
                              {searchHistory[group.id].attempts.map((attempt) => (
                                <tr key={attempt.id} className="border-b last:border-0">
                                  <td className="px-3 py-2 text-muted-foreground">
                                    {new Date(attempt.attempted_at).toLocaleString('ja-JP')}
                                  </td>
                                  <td className="px-3 py-2">
                                    {attempt.keyword || '-'}
                                  </td>
                                  <td className="px-3 py-2">
                                    <Badge variant="outline" className="capitalize text-xs">
                                      {attempt.search_engine}
                                    </Badge>
                                  </td>
                                  <td className="px-3 py-2">
                                    {attempt.success ? (
                                      <span className="flex items-center gap-1 text-green-600">
                                        <CheckCircle className="h-3.5 w-3.5" />
                                        成功
                                      </span>
                                    ) : (
                                      <span className="flex items-center gap-1 text-red-600">
                                        <XCircle className="h-3.5 w-3.5" />
                                        失敗
                                      </span>
                                    )}
                                  </td>
                                  <td className="px-3 py-2">
                                    {attempt.results_count}件
                                  </td>
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        </div>
                      ) : (
                        <p className="text-center py-4 text-muted-foreground text-sm">
                          検索履歴はまだありません
                        </p>
                      )}
                    </div>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* Create/Edit Group Dialog */}
      <Dialog open={openGroupDialog} onOpenChange={setOpenGroupDialog}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle>
              {editingGroup ? 'キーワードグループを編集' : 'キーワードグループを作成'}
            </DialogTitle>
            <DialogDescription>
              キーワードグループの設定を構成
            </DialogDescription>
          </DialogHeader>
          
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label htmlFor="baseKeyword">ベースキーワード</Label>
              <Input
                id="baseKeyword"
                value={baseKeyword}
                onChange={(e) => setBaseKeyword(e.target.value)}
                placeholder="例: キーワード, 検索語"
              />
            </div>
            
            <div className="space-y-2">
              <Label>検索エンジン</Label>
              <div className="flex flex-wrap gap-4">
                {SEARCH_ENGINES.map((engine) => (
                  <div key={engine} className="flex items-center space-x-2">
                    <Checkbox
                      id={`engine-${engine}`}
                      checked={selectedEngines.includes(engine)}
                      onCheckedChange={() => toggleSearchEngine(engine)}
                    />
                    <label
                      htmlFor={`engine-${engine}`}
                      className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70 capitalize"
                    >
                      {engine}
                    </label>
                  </div>
                ))}
              </div>
            </div>

            <div className="space-y-2">
              <Label htmlFor="targetPosition">目標順位</Label>
              <Input
                id="targetPosition"
                type="number"
                min={1}
                max={100}
                value={targetPosition}
                onChange={(e) => setTargetPosition(parseInt(e.target.value))}
              />
              <p className="text-sm text-muted-foreground">
                検索結果で目指す順位を設定してください
              </p>
            </div>
          </div>
          
          <DialogFooter>
            <Button variant="outline" onClick={handleCloseGroupDialog}>
              キャンセル
            </Button>
            <Button onClick={handleSaveGroup} disabled={!baseKeyword}>
              {editingGroup ? 'グループを更新' : 'グループを作成'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Add Variation Dialog */}
      <Dialog open={openVariationDialog} onOpenChange={setOpenVariationDialog}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle>バリエーションを追加</DialogTitle>
            <DialogDescription>
              ベース: <strong>{selectedGroup?.base_keyword}</strong>
            </DialogDescription>
          </DialogHeader>
          
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label htmlFor="additionalKeyword">追加キーワード</Label>
              <div className="relative">
                <Input
                  id="additionalKeyword"
                  value={additionalKeyword}
                  onChange={(e) => {
                    setAdditionalKeyword(e.target.value);
                    fetchSuggestions(`${selectedGroup?.base_keyword} ${e.target.value}`.trim());
                  }}
                  placeholder="入力して候補を表示..."
                />
                {suggestionLoading && (
                  <RefreshCw className="absolute right-3 top-1/2 -translate-y-1/2 h-4 w-4 animate-spin text-muted-foreground" />
                )}
              </div>
              <p className="text-sm text-muted-foreground">
                組み合わせ: <strong>{selectedGroup?.base_keyword} {additionalKeyword}</strong>
              </p>
            </div>
            
            {suggestions.length > 0 && (
              <div className="space-y-2">
                <p className="text-sm text-muted-foreground">人気の候補:</p>
                <div className="flex flex-wrap gap-2">
                  {suggestions.slice(0, 6).map((suggestion) => (
                    <Badge
                      key={suggestion}
                      variant="secondary"
                      className="cursor-pointer hover:bg-primary hover:text-primary-foreground"
                      onClick={() => {
                        const baseLower = selectedGroup?.base_keyword.toLowerCase() || '';
                        const suggestionLower = suggestion.toLowerCase();
                        if (suggestionLower.startsWith(baseLower)) {
                          const additional = suggestion.substring(baseLower.length).trim();
                          setAdditionalKeyword(additional);
                        } else {
                          setAdditionalKeyword(suggestion);
                        }
                      }}
                    >
                      {suggestion}
                    </Badge>
                  ))}
                </div>
              </div>
            )}
          </div>
          
          <DialogFooter>
            <Button variant="outline" onClick={handleCloseVariationDialog}>
              キャンセル
            </Button>
            <Button onClick={handleAddVariation} disabled={!additionalKeyword}>
              バリエーションを追加
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default KeywordGroups;