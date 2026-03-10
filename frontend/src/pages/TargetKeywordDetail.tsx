import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { ArrowLeft } from 'lucide-react';
import { api } from '../api/client';
import { Loading } from '../components/Loading';
import { cn } from '@/lib/utils';

interface TargetKeyword {
  id: string;
  base_keyword: string;
  target_phrase: string;
  combined_keyword: string;
  search_engines: string[];
  target_position: number;
  search_volume: number;
  is_subscribed: boolean;
  appeared_in_autocomplete: boolean;
  current_rank?: number;
  last_checked_at?: string;
  last_autocomplete_check?: string;
}

interface AutocompleteHistory {
  id: string;
  search_engine: string;
  base_keyword: string;
  combined_keyword: string;
  appeared_in_suggestions: boolean;
  suggestion_position?: number;
  all_suggestions: string[];
  screenshot_path?: string;
  checked_at: string;
}

interface RankHistory {
  id: string;
  search_engine: string;
  position: number;
  page_title?: string;
  page_url?: string;
  checked_at: string;
}

const TargetKeywordDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [keyword, setKeyword] = useState<TargetKeyword | null>(null);
  const [autocompleteHistory, setAutocompleteHistory] = useState<AutocompleteHistory[]>([]);
  const [rankHistory, setRankHistory] = useState<RankHistory[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (id) {
      loadData();
    }
  }, [id]);

  const loadData = async () => {
    try {
      setLoading(true);
      const [keywordData, autocompleteData, rankData] = await Promise.all([
        api.getTargetKeyword(id!),
        api.getAutocompleteHistory(id!),
        api.getTargetRankHistory(id!),
      ]);
      setKeyword(keywordData);
      setAutocompleteHistory(autocompleteData || []);
      setRankHistory(rankData || []);
    } catch (error) {
      console.error('Failed to load data:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleBack = () => {
    navigate(-1);
  };

  if (loading) {
    return <Loading message="Loading target keyword details..." />;
  }

  if (!keyword) {
    return (
      <div className="p-4">
        <p>Target keyword not found</p>
        <Button onClick={handleBack} className="mt-4">
          <ArrowLeft className="mr-2 h-4 w-4" />
          Back
        </Button>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center gap-4">
        <Button variant="ghost" onClick={handleBack}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          Back
        </Button>
        <h1 className="text-3xl font-bold">{keyword.combined_keyword}</h1>
      </div>

      {/* Keyword Info */}
      <div className="grid gap-6 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Details</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <p className="text-sm text-muted-foreground">Base Keyword</p>
              <p className="font-medium">{keyword.base_keyword}</p>
            </div>

            <div>
              <p className="text-sm text-muted-foreground">Target Phrase</p>
              <p className="font-medium">{keyword.target_phrase}</p>
            </div>

            <div>
              <p className="text-sm text-muted-foreground">Search Engines</p>
              <div className="flex gap-2 mt-1">
                {keyword.search_engines.map((engine) => (
                  <Badge key={engine} variant="secondary" className="capitalize">
                    {engine}
                  </Badge>
                ))}
              </div>
            </div>

            <div>
              <p className="text-sm text-muted-foreground">Target Rank Position</p>
              <p className="font-medium">#{keyword.target_position}</p>
            </div>

            <div>
              <p className="text-sm text-muted-foreground">Search Volume</p>
              <p className="font-medium">{keyword.search_volume.toLocaleString()} searches/mo</p>
            </div>

            <div>
              <p className="text-sm text-muted-foreground">Status</p>
              <div className="flex gap-2 mt-1">
                <Badge 
                  className={cn(
                    keyword.is_subscribed 
                      ? "bg-green-100 text-green-800 border-green-200" 
                      : "bg-yellow-100 text-yellow-800 border-yellow-200"
                  )}
                >
                  {keyword.is_subscribed ? 'Subscribed' : 'Not Subscribed'}
                </Badge>
                <Badge 
                  className={cn(
                    keyword.appeared_in_autocomplete 
                      ? "bg-green-100 text-green-800 border-green-200" 
                      : "bg-gray-100 text-gray-800 border-gray-200"
                  )}
                >
                  {keyword.appeared_in_autocomplete ? 'In Autocomplete' : 'Not in Autocomplete'}
                </Badge>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Current Status</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            {keyword.current_rank && (
              <div>
                <p className="text-sm text-muted-foreground">Current Search Rank</p>
                <p className="text-4xl font-bold text-primary">#{keyword.current_rank}</p>
              </div>
            )}
            
            {keyword.last_autocomplete_check && (
              <div>
                <p className="text-sm text-muted-foreground">Last Autocomplete Check</p>
                <p className="font-medium">
                  {new Date(keyword.last_autocomplete_check).toLocaleString('ja-JP')}
                </p>
              </div>
            )}
            
            {keyword.last_checked_at && (
              <div>
                <p className="text-sm text-muted-foreground">Last Rank Check</p>
                <p className="font-medium">
                  {new Date(keyword.last_checked_at).toLocaleString('ja-JP')}
                </p>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Tabs */}
      <Tabs defaultValue="autocomplete" className="w-full">
        <TabsList>
          <TabsTrigger value="autocomplete">Autocomplete History</TabsTrigger>
          <TabsTrigger value="rank">Search Rank History</TabsTrigger>
        </TabsList>

        <TabsContent value="autocomplete">
          {autocompleteHistory.length === 0 ? (
            <Card>
              <CardContent className="text-center py-8">
                <p className="text-muted-foreground">No autocomplete history available yet</p>
              </CardContent>
            </Card>
          ) : (
            <div className="space-y-4">
              {autocompleteHistory.map((history) => (
                <Card key={history.id}>
                  <CardContent className="p-6">
                    <div className="flex justify-between items-start mb-4">
                      <div>
                        <h3 className="text-lg font-semibold">
                          {history.search_engine.toUpperCase()} - {new Date(history.checked_at).toLocaleString('ja-JP')}
                        </h3>
                        <Badge 
                          className={cn(
                            history.appeared_in_suggestions 
                              ? "bg-green-100 text-green-800 border-green-200" 
                              : "bg-red-100 text-red-800 border-red-200"
                          )}
                        >
                          {history.appeared_in_suggestions 
                            ? `Position #${history.suggestion_position}` 
                            : 'Not Found'}
                        </Badge>
                      </div>
                    </div>

                    {history.screenshot_path && (
                      <div className="mb-4">
                        <p className="text-sm text-muted-foreground mb-2">Screenshot:</p>
                        <img
                          src={`/screenshots/${history.screenshot_path.split('/').pop()}`}
                          alt="Autocomplete screenshot"
                          className="max-w-full max-h-[400px] object-contain border rounded"
                        />
                      </div>
                    )}

                    {history.all_suggestions && history.all_suggestions.length > 0 && (
                      <div>
                        <p className="text-sm text-muted-foreground mb-2">All Suggestions:</p>
                        <div className="border rounded-md overflow-hidden">
                          <Table>
                            <TableHeader>
                              <TableRow>
                                <TableHead>Position</TableHead>
                                <TableHead>Suggestion</TableHead>
                              </TableRow>
                            </TableHeader>
                            <TableBody>
                              {history.all_suggestions.slice(0, 10).map((suggestion, index) => (
                                <TableRow 
                                  key={index}
                                  className={cn(
                                    history.appeared_in_suggestions && history.suggestion_position === index + 1 
                                      ? "bg-green-50" 
                                      : ""
                                  )}
                                >
                                  <TableCell>#{index + 1}</TableCell>
                                  <TableCell>{suggestion}</TableCell>
                                </TableRow>
                              ))}
                            </TableBody>
                          </Table>
                        </div>
                      </div>
                    )}
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </TabsContent>

        <TabsContent value="rank">
          <Card>
            <CardContent className="p-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Date</TableHead>
                    <TableHead>Engine</TableHead>
                    <TableHead>Position</TableHead>
                    <TableHead>Page Title</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {rankHistory.length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={4} className="text-center py-8 text-muted-foreground">
                        No rank history available yet
                      </TableCell>
                    </TableRow>
                  ) : (
                    rankHistory.map((rank) => (
                      <TableRow key={rank.id}>
                        <TableCell>{new Date(rank.checked_at).toLocaleString('ja-JP')}</TableCell>
                        <TableCell>{rank.search_engine}</TableCell>
                        <TableCell>#{rank.position}</TableCell>
                        <TableCell>
                          {rank.page_title && rank.page_url ? (
                            <a 
                              href={rank.page_url} 
                              target="_blank" 
                              rel="noopener noreferrer"
                              className="text-primary hover:underline"
                            >
                              {rank.page_title}
                            </a>
                          ) : (
                            '-'
                          )}
                        </TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
};

export default TargetKeywordDetail;