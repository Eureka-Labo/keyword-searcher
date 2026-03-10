import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Checkbox } from '@/components/ui/checkbox';
import { Plus, Edit, Trash2 } from 'lucide-react';
import { api } from '../api/client';
import { Keyword } from '../types';
import { Loading } from '../components/Loading';
import { cn } from '@/lib/utils';

const SEARCH_ENGINES = ['google', 'bing', 'yahoo'];

const Keywords: React.FC = () => {
  const navigate = useNavigate();
  const [keywords, setKeywords] = useState<Keyword[]>([]);
  const [loading, setLoading] = useState(true);
  const [openDialog, setOpenDialog] = useState(false);
  const [editingKeyword, setEditingKeyword] = useState<Keyword | null>(null);
  const [error, setError] = useState('');
  const [formData, setFormData] = useState({
    keyword: '',
    searchEngines: [] as string[],
    targetPosition: 1,
  });

  useEffect(() => {
    loadKeywords();
  }, []);

  const loadKeywords = async () => {
    try {
      const data = await api.getKeywords();
      setKeywords(data || []);
    } catch (error) {
      console.error('Failed to load keywords:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleOpenDialog = (keyword?: Keyword) => {
    if (keyword) {
      setEditingKeyword(keyword);
      setFormData({
        keyword: keyword.keyword,
        searchEngines: keyword.search_engines,
        targetPosition: keyword.target_position,
      });
    } else {
      setEditingKeyword(null);
      setFormData({
        keyword: '',
        searchEngines: [],
        targetPosition: 1,
      });
    }
    setOpenDialog(true);
  };

  const handleCloseDialog = () => {
    setOpenDialog(false);
    setEditingKeyword(null);
    setError('');
  };

  const handleSubmit = async () => {
    if (!formData.keyword || formData.searchEngines.length === 0) {
      setError('Please fill in all required fields');
      return;
    }

    try {
      if (editingKeyword) {
        await api.updateKeyword(
          editingKeyword.id,
          formData.keyword,
          formData.searchEngines,
          formData.targetPosition,
          editingKeyword.is_active
        );
      } else {
        await api.createKeyword(formData.keyword, formData.searchEngines, formData.targetPosition);
      }
      await loadKeywords();
      handleCloseDialog();
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to save keyword');
    }
  };

  const handleDelete = async (id: string) => {
    if (!window.confirm('Are you sure you want to delete this keyword?')) return;

    try {
      await api.deleteKeyword(id);
      await loadKeywords();
    } catch (err: any) {
      alert(err.response?.data?.error || 'Failed to delete keyword');
    }
  };

  const toggleSearchEngine = (engine: string) => {
    setFormData(prev => ({
      ...prev,
      searchEngines: prev.searchEngines.includes(engine)
        ? prev.searchEngines.filter(e => e !== engine)
        : [...prev.searchEngines, engine]
    }));
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-3xl font-bold">Keywords</h1>
        <Button onClick={() => handleOpenDialog()}>
          <Plus className="mr-2 h-4 w-4" />
          Add Keyword
        </Button>
      </div>

      <Card>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Keyword</TableHead>
                <TableHead>Search Engines</TableHead>
                <TableHead>Target Position</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center py-8">
                    <Loading message="Loading keywords..." />
                  </TableCell>
                </TableRow>
              ) : keywords.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center py-8 text-muted-foreground">
                    No keywords found
                  </TableCell>
                </TableRow>
              ) : (
                keywords.map((keyword) => (
                  <TableRow key={keyword.id}>
                    <TableCell className="font-medium">{keyword.keyword}</TableCell>
                    <TableCell>
                      <div className="flex gap-1">
                        {keyword.search_engines.map((engine) => (
                          <Badge key={engine} variant="secondary" className="capitalize">
                            {engine}
                          </Badge>
                        ))}
                      </div>
                    </TableCell>
                    <TableCell>#{keyword.target_position}</TableCell>
                    <TableCell>
                      <Badge 
                        className={cn(
                          keyword.is_active 
                            ? "bg-green-100 text-green-800 border-green-200" 
                            : "bg-red-100 text-red-800 border-red-200"
                        )}
                      >
                        {keyword.is_active ? 'Active' : 'Inactive'}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right">
                      <Button 
                        variant="ghost" 
                        size="icon"
                        onClick={() => navigate(`/keywords/${keyword.id}`)}
                      >
                        <Edit className="h-4 w-4" />
                      </Button>
                      <Button 
                        variant="ghost" 
                        size="icon"
                        onClick={() => handleDelete(keyword.id)}
                        className="text-red-600 hover:text-red-700 hover:bg-red-50"
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <Dialog open={openDialog} onOpenChange={setOpenDialog}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle>
              {editingKeyword ? 'Edit Keyword' : 'Add New Keyword'}
            </DialogTitle>
            <DialogDescription>
              Configure keyword tracking settings
            </DialogDescription>
          </DialogHeader>
          
          <div className="space-y-4 py-4">
            {error && (
              <Alert variant="destructive">
                <AlertDescription>{error}</AlertDescription>
              </Alert>
            )}
            
            <div className="space-y-2">
              <Label htmlFor="keyword">Keyword</Label>
              <Input
                id="keyword"
                value={formData.keyword}
                onChange={(e) => setFormData({ ...formData, keyword: e.target.value })}
                placeholder="Enter keyword"
              />
            </div>
            
            <div className="space-y-2">
              <Label>Search Engines</Label>
              <div className="flex flex-wrap gap-4">
                {SEARCH_ENGINES.map((engine) => (
                  <div key={engine} className="flex items-center space-x-2">
                    <Checkbox
                      id={engine}
                      checked={formData.searchEngines.includes(engine)}
                      onCheckedChange={() => toggleSearchEngine(engine)}
                    />
                    <label
                      htmlFor={engine}
                      className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70 capitalize"
                    >
                      {engine}
                    </label>
                  </div>
                ))}
              </div>
            </div>

            <div className="space-y-2">
              <Label htmlFor="targetPosition">Target Position</Label>
              <Input
                id="targetPosition"
                type="number"
                min={1}
                value={formData.targetPosition}
                onChange={(e) => setFormData({ ...formData, targetPosition: parseInt(e.target.value) })}
              />
            </div>
          </div>
          
          <DialogFooter>
            <Button variant="outline" onClick={handleCloseDialog}>
              Cancel
            </Button>
            <Button onClick={handleSubmit}>
              {editingKeyword ? 'Update' : 'Create'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default Keywords;