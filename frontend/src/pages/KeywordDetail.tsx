import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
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
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts';
import { api } from '../api/client';
import { Keyword, Ranking } from '../types';
import { Loading } from '../components/Loading';
import { cn } from '@/lib/utils';

const KeywordDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [keyword, setKeyword] = useState<Keyword | null>(null);
  const [rankings, setRankings] = useState<Ranking[]>([]);
  const [loading, setLoading] = useState(true);
  const [exportingPDF, setExportingPDF] = useState(false);
  const [exportingExcel, setExportingExcel] = useState(false);

  useEffect(() => {
    if (id) {
      loadKeywordData();
    }
  }, [id]);

  const loadKeywordData = async () => {
    try {
      const [keywordData, rankingsData] = await Promise.all([
        api.getKeywords().then((keywords) => (keywords || []).find((k: Keyword) => k.id === id)),
        api.getRankings(id!),
      ]);
      setKeyword(keywordData || null);
      setRankings(rankingsData || []);
    } catch (error) {
      console.error('Failed to load keyword data:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleExportPDF = async () => {
    if (!id) return;
    setExportingPDF(true);
    try {
      const blob = await api.generatePDF(id);
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `keyword-report-${keyword?.keyword}.pdf`;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
    } catch (error) {
      console.error('Failed to export PDF:', error);
      alert('Failed to export PDF');
    } finally {
      setExportingPDF(false);
    }
  };

  const handleExportExcel = async () => {
    if (!id) return;
    setExportingExcel(true);
    try {
      const blob = await api.generateExcel(id);
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `keyword-report-${keyword?.keyword}.xlsx`;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
    } catch (error) {
      console.error('Failed to export Excel:', error);
      alert('Failed to export Excel');
    } finally {
      setExportingExcel(false);
    }
  };

  const getChartData = () => {
    const data: { [key: string]: any }[] = [];
    const groupedByDate: { [key: string]: any } = {};

    rankings.forEach((ranking) => {
      const date = new Date(ranking.checked_at).toLocaleDateString('ja-JP');
      if (!groupedByDate[date]) {
        groupedByDate[date] = { date };
      }
      groupedByDate[date][ranking.search_engine] = ranking.position;
    });

    Object.keys(groupedByDate)
      .sort()
      .forEach((date) => {
        data.push(groupedByDate[date]);
      });

    return data;
  };

  const chartData = getChartData();
  const searchEngines = keyword ? keyword.search_engines : [];
  const colors = ['#8884d8', '#82ca9d', '#ffc658'];

  if (loading) {
    return <Loading message="Loading keyword details..." />;
  }

  if (!keyword) {
    return <p>Keyword not found</p>;
  }

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold">{keyword.keyword}</h1>

      <div className="grid gap-6 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Details</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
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
              <p className="text-sm text-muted-foreground">Target Position</p>
              <p className="font-medium">#{keyword.target_position}</p>
            </div>

            <div>
              <p className="text-sm text-muted-foreground">Status</p>
              <Badge 
                className={cn(
                  keyword.is_active 
                    ? "bg-green-100 text-green-800 border-green-200" 
                    : "bg-red-100 text-red-800 border-red-200"
                )}
              >
                {keyword.is_active ? 'Active' : 'Inactive'}
              </Badge>
            </div>

            {keyword.search_volume && (
              <div>
                <p className="text-sm text-muted-foreground">Monthly Search Volume</p>
                <p className="font-medium">{keyword.search_volume.toLocaleString()}</p>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Export</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="flex gap-2">
              <Button 
                variant="outline" 
                onClick={handleExportPDF}
                disabled={exportingPDF}
              >
                {exportingPDF ? 'Exporting...' : 'Export PDF'}
              </Button>
              <Button 
                variant="outline" 
                onClick={handleExportExcel}
                disabled={exportingExcel}
              >
                {exportingExcel ? 'Exporting...' : 'Export Excel'}
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Ranking History</CardTitle>
        </CardHeader>
        <CardContent>
          {chartData.length > 0 ? (
            <ResponsiveContainer width="100%" height={300}>
              <LineChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="date" />
                <YAxis reversed domain={['dataMax + 5', 'dataMin - 5']} />
                <Tooltip />
                <Legend />
                {searchEngines.map((engine, index) => (
                  <Line
                    key={engine}
                    type="monotone"
                    dataKey={engine}
                    stroke={colors[index]}
                    strokeWidth={2}
                  />
                ))}
              </LineChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-muted-foreground">No ranking data available yet</p>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Recent Rankings</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Date</TableHead>
                <TableHead>Engine</TableHead>
                <TableHead>Position</TableHead>
                <TableHead>Page</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rankings.slice(0, 20).map((ranking) => (
                <TableRow key={ranking.id}>
                  <TableCell>
                    {new Date(ranking.checked_at).toLocaleString('ja-JP')}
                  </TableCell>
                  <TableCell>{ranking.search_engine}</TableCell>
                  <TableCell>#{ranking.position}</TableCell>
                  <TableCell>
                    {ranking.page_title && (
                      <a 
                        href={ranking.page_url} 
                        target="_blank" 
                        rel="noopener noreferrer"
                        className="text-primary hover:underline"
                      >
                        {ranking.page_title}
                      </a>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
};

export default KeywordDetail;