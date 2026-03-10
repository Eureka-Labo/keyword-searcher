import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { 
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Checkbox } from '@/components/ui/checkbox';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';

import { 
  Plus, 
  Trash2, 
  TrendingUp, 
  Search, 
  CheckCircle, 
  XCircle,
  Info,
  Pencil
} from 'lucide-react';
import { api } from '../api/client';
import { Loading } from '../components/Loading';
import { cn } from '@/lib/utils';

const SEARCH_ENGINES = ['google', 'bing', 'yahoo'];

interface TargetKeyword {
  id: string;
  group_id: string;
  base_keyword: string;
  target_phrase: string;
  combined_keyword: string;
  search_engines: string[];
  target_position: number;
  search_volume: number;
  base_keyword_search_volume?: number;
  is_subscribed: boolean;
  subscription_end?: string;
  daily_check_count: number;
  last_checked_at?: string;
  current_rank?: number;
  is_active: boolean;
  created_at: string;
  initial_search_status?: string;
  initial_search_completed?: number;
  initial_search_count?: number;
}

interface KeywordGroup {
  id: string;
  base_keyword: string;
  search_engines: string[];
}

const TargetKeywords: React.FC = () => {
  const { groupId } = useParams<{ groupId?: string }>();
  const navigate = useNavigate();
  const [targetKeywords, setTargetKeywords] = useState<TargetKeyword[]>([]);
  const [groups, setGroups] = useState<KeywordGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [openDialog, setOpenDialog] = useState(false);
  const [selectedGroupId, setSelectedGroupId] = useState(groupId || '');
  const [targetPhrase, setTargetPhrase] = useState('');
  const [selectedEngines, setSelectedEngines] = useState<string[]>(['google']);
  const [targetPosition, setTargetPosition] = useState(1);
  const [dailyCheckCount, setDailyCheckCount] = useState<number | null>(null);
  const [editingKeyword, setEditingKeyword] = useState<TargetKeyword | null>(null);
  const [isEditMode, setIsEditMode] = useState(false);

  useEffect(() => {
    loadData();
  }, [groupId]);

  const loadData = async () => {
    try {
      const groupsData = await api.getKeywordGroups();
      setGroups(groupsData || []);

      let keywordsData;
      if (groupId) {
        keywordsData = await api.getTargetKeywordsByGroup(groupId);
      } else {
        keywordsData = await api.getTargetKeywords();
      }
      setTargetKeywords(keywordsData || []);
    } catch (error) {
      console.error('Failed to load data:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleOpenDialog = () => {
    setSelectedGroupId(groupId || (groups[0]?.id ?? ''));
    setTargetPhrase('');
    setSelectedEngines(['google']);
    setTargetPosition(1);
    setDailyCheckCount(null); // null means auto-calculated based on search volume
    setOpenDialog(true);
  };

  const handleCloseDialog = () => {
    setOpenDialog(false);
    setEditingKeyword(null);
    setIsEditMode(false);
  };

  const handleOpenEditDialog = (keyword: TargetKeyword) => {
    setEditingKeyword(keyword);
    setIsEditMode(true);
    setSelectedGroupId(keyword.group_id);
    setTargetPhrase(keyword.target_phrase);
    setSelectedEngines(keyword.search_engines);
    setTargetPosition(keyword.target_position);
    setDailyCheckCount(keyword.daily_check_count);
    setOpenDialog(true);
  };

  const handleUpdate = async () => {
    if (!editingKeyword || !targetPhrase) return;

    console.log('Updating target keyword:', {
      id: editingKeyword.id,
      targetPhrase,
      selectedEngines,
      targetPosition,
      isActive: editingKeyword.is_active,
      dailyCheckCount: dailyCheckCount || undefined
    });

    try {
      const result = await api.updateTargetKeyword(
        editingKeyword.id,
        targetPhrase,
        selectedEngines,
        targetPosition,
        editingKeyword.is_active,
        dailyCheckCount || undefined
      );
      console.log('Update result:', result);
      await loadData();
      handleCloseDialog();
    } catch (error) {
      console.error('Failed to update target keyword:', error);
      alert('Failed to update: ' + (error as Error).message);
    }
  };

  const handleCreate = async () => {
    if (!selectedGroupId || !targetPhrase) return;

    try {
      await api.createTargetKeyword(
        selectedGroupId,
        targetPhrase,
        selectedEngines,
        targetPosition,
        dailyCheckCount || undefined // Pass undefined if null/0 to use auto-calculation
      );
      await loadData();
      handleCloseDialog();
    } catch (error) {
      console.error('Failed to create target keyword:', error);
    }
  };

  const handleDelete = async (id: string) => {
    if (!window.confirm('このターゲットキーワードを削除してもよろしいですか？')) return;

    try {
      await api.deleteTargetKeyword(id);
      await loadData();
    } catch (error) {
      console.error('Failed to delete target keyword:', error);
    }
  };

  const handleSubscribe = async (id: string) => {
    try {
      await api.subscribeTargetKeyword(id, 1);
      await loadData();
    } catch (error) {
      console.error('Failed to subscribe:', error);
    }
  };

  const handleUnsubscribe = async (id: string) => {
    try {
      await api.unsubscribeTargetKeyword(id);
      await loadData();
    } catch (error) {
      console.error('Failed to unsubscribe:', error);
    }
  };

  const getSearchFrequencyLabel = (volume: number, dailyChecks: number) => {
    if (volume < 100) return `低検索量 (${dailyChecks}回/日)`;
    if (volume < 1000) return `中検索量 (${dailyChecks}回/日)`;
    if (volume < 10000) return `高検索量 (${dailyChecks}回/日)`;
    if (volume < 100000) return `非常に高い検索量 (${dailyChecks}回/日)`;
    return `極めて高い検索量 (${dailyChecks}回/日)`;
  };

  const toggleSearchEngine = (engine: string) => {
    setSelectedEngines(prev =>
      prev.includes(engine)
        ? prev.filter(e => e !== engine)
        : [...prev, engine]
    );
  };

  if (loading) {
    return <Loading message="ターゲットキーワードを読み込み中..." />;
  }

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold">ターゲットキーワード</h1>
          <p className="text-muted-foreground">
            特定ターゲット向けの組み合わせキーワードを追跡
          </p>
        </div>
        <Button onClick={handleOpenDialog}>
          <Plus className="mr-2 h-4 w-4" />
          ターゲットキーワードを追加
        </Button>
      </div>

      {/* Info Alert */}
      <Alert>
        <Info className="h-4 w-4" />
        <AlertTitle>仕組みについて</AlertTitle>
        <AlertDescription>
          ベースキーワードとターゲットフレーズを組み合わせます。検索量に基づいて毎日チェックします：
          低検索量（&lt;100）: 1回/日、中検索量（100-1K）: 2回/日、高検索量（1K-10K）: 3回/日、
          非常に高い検索量（10K-100K）: 5回/日、極めて高い検索量（100K+）: 10回/日
        </AlertDescription>
      </Alert>

      {/* Target Keywords List */}
      {targetKeywords.length === 0 ? (
        <Card className="text-center py-12">
          <CardContent>
            <Avatar className="h-20 w-20 mx-auto mb-4 bg-muted">
              <AvatarFallback className="bg-muted">
                <Search className="h-10 w-10 text-muted-foreground" />
              </AvatarFallback>
            </Avatar>
            <h2 className="text-xl font-semibold mb-2">ターゲットキーワードがありません</h2>
            <p className="text-muted-foreground mb-4">
              組み合わせ検索語の追跡を開始するには、最初のターゲットキーワードを追加してください
            </p>
            <Button onClick={handleOpenDialog}>
              <Plus className="mr-2 h-4 w-4" />
              最初のターゲットキーワードを追加
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-4">
          {targetKeywords.map((tk) => (
            <Card key={tk.id} className="overflow-hidden">
              <CardContent className="p-6">
                <div className="flex justify-between items-start">
                  <div className="flex-1">
                    <div className="flex items-center gap-3 mb-3">
                      <h3 className="text-xl font-semibold">{tk.combined_keyword}</h3>
                      <Badge 
                        className={cn(
                          tk.is_active 
                            ? "bg-green-100 text-green-800 border-green-200" 
                            : "bg-gray-100 text-gray-800 border-gray-200"
                        )}
                      >
                        {tk.is_active ? 'アクティブ' : '非アクティブ'}
                      </Badge>
                      
                      {tk.is_subscribed ? (
                        <Badge className="bg-blue-100 text-blue-800 border-blue-200">
                          <CheckCircle className="h-3 w-3 mr-1" />
                          購読中
                        </Badge>
                      ) : (
                        <Badge variant="outline" className="text-yellow-600 border-yellow-300">
                          未購読
                        </Badge>
                      )}
                    </div>

                    <div className="flex flex-wrap gap-2 mb-3">
                      {tk.search_engines.map((engine) => (
                        <Badge key={engine} variant="outline" className="capitalize">
                          {engine}
                        </Badge>
                      ))}
                      <Badge variant="outline">目標: #{tk.target_position}</Badge>
                      <Badge variant="secondary">
                        {tk.search_volume.toLocaleString()} 検索/月 (組み合わせ)
                      </Badge>
                      {tk.base_keyword_search_volume !== undefined && tk.base_keyword_search_volume > 0 && (
                        <Badge variant="outline" className="text-green-600">
                          ベース: {tk.base_keyword_search_volume.toLocaleString()}/月
                        </Badge>
                      )}
                      <Badge variant="outline" className="text-blue-600">
                        {getSearchFrequencyLabel(tk.search_volume, tk.daily_check_count)}
                      </Badge>
                    </div>

                    <div className="flex items-center gap-6 text-sm text-muted-foreground">
                      <span>ベース: <strong>{tk.base_keyword}</strong> | ターゲット: <strong>{tk.target_phrase}</strong></span>
                      {tk.current_rank && (
                        <span>現在の順位: <strong>#{tk.current_rank}</strong></span>
                      )}
                      {tk.last_checked_at && (
                        <span>最終チェック: {new Date(tk.last_checked_at).toLocaleString()}</span>
                      )}
                      {tk.initial_search_status && tk.initial_search_status !== 'completed' && (
                        <span className="text-amber-600">
                          初期検索: <strong>{tk.initial_search_completed || 0}/{tk.initial_search_count || 0}</strong>
                          <span className="ml-1">({Math.round(((tk.initial_search_completed || 0) / (tk.initial_search_count || 1)) * 100)}%)</span>
                        </span>
                      )}
                      {tk.initial_search_status === 'completed' && (
                        <span className="text-green-600">
                          初期検索: <strong>完了</strong> ✓
                        </span>
                      )}
                    </div>
                  </div>

                  <div className="flex gap-2">
                    {tk.is_subscribed ? (
                      <Button 
                        variant="outline" 
                        size="sm"
                        onClick={() => handleUnsubscribe(tk.id)}
                      >
                        <XCircle className="mr-1 h-4 w-4" />
                        購読解除
                      </Button>
                    ) : (
                      <Button 
                        size="sm"
                        onClick={() => handleSubscribe(tk.id)}
                      >
                        <CheckCircle className="mr-1 h-4 w-4" />
                        購読
                      </Button>
                    )}
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => navigate(`/target-keywords/detail/${tk.id}`)}
                    >
                      <TrendingUp className="h-4 w-4" />
                    </Button>
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => handleOpenEditDialog(tk)}
                      className="text-blue-600 hover:text-blue-700 hover:bg-blue-50"
                    >
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => handleDelete(tk.id)}
                      className="text-red-600 hover:text-red-700 hover:bg-red-50"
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

      {/* Create/Edit Dialog */}
      <Dialog open={openDialog} onOpenChange={setOpenDialog}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle>
              {isEditMode ? 'ターゲットキーワードを編集' : 'ターゲットキーワードを追加'}
            </DialogTitle>
            <DialogDescription>
              {isEditMode
                ? '既存のターゲットキーワードを更新'
                : '新しい組み合わせターゲットキーワードを作成'}
            </DialogDescription>
          </DialogHeader>
          
          <div className="space-y-4 py-4">
            {!groupId && !isEditMode && (
              <div className="space-y-2">
                <Label htmlFor="group">ベースキーワードグループ</Label>
                <select
                  id="group"
                  value={selectedGroupId}
                  onChange={(e) => setSelectedGroupId(e.target.value)}
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {groups.map((group) => (
                    <option key={group.id} value={group.id}>
                      {group.base_keyword}
                    </option>
                  ))}
                </select>
              </div>
            )}

            <div className="space-y-2">
              <Label htmlFor="targetPhrase">
                ターゲットフレーズ
                {isEditMode && <span className="text-xs text-muted-foreground ml-2">(編集不可)</span>}
              </Label>
              <Input
                id="targetPhrase"
                value={targetPhrase}
                onChange={(e) => setTargetPhrase(e.target.value)}
                placeholder="例: ターゲットフレーズ"
                disabled={isEditMode}
              />
              {selectedGroupId && targetPhrase && (
                <p className="text-sm text-muted-foreground">
                  組み合わせ: <strong>{groups.find(g => g.id === selectedGroupId)?.base_keyword} {targetPhrase}</strong>
                </p>
              )}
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
            </div>

            <div className="space-y-2">
              <Label htmlFor="dailyCheckCount">
                デイリーチェック回数
                <span className="text-xs text-muted-foreground ml-2">(空白 = 自動計算)</span>
              </Label>
              <Input
                id="dailyCheckCount"
                type="number"
                min={1}
                max={50}
                placeholder="自動計算"
                value={dailyCheckCount || ''}
                onChange={(e) => {
                  const value = e.target.value;
                  setDailyCheckCount(value ? parseInt(value) : null);
                }}
              />
              <p className="text-xs text-muted-foreground">
                空白の場合、検索量に基づいて自動計算されます（1-10回/日）
              </p>
            </div>
          </div>
          
          <DialogFooter>
            <Button variant="outline" onClick={handleCloseDialog}>
              キャンセル
            </Button>
            {isEditMode ? (
              <Button onClick={handleUpdate} disabled={!targetPhrase}>
                ターゲットキーワードを更新
              </Button>
            ) : (
              <Button onClick={handleCreate} disabled={!selectedGroupId || !targetPhrase}>
                ターゲットキーワードを追加
              </Button>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default TargetKeywords;