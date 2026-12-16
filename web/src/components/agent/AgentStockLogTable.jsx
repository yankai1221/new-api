/*
Copyright (C) 2025 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

import React, { useEffect, useState } from 'react';
import { Empty, Table, Tag } from '@douyinfe/semi-ui';
import { API, renderQuota, showError, timestamp2string } from '../../helpers';

const PAGE_SIZE = 10;

export const STOCK_LOG_TYPES = {
  1: { text: '进货入账', color: 'green' },
  2: { text: '生成卡密', color: 'blue' },
  3: { text: '作废退回', color: 'cyan' },
  4: { text: '管理员调整', color: 'orange' },
};

// 进货余额明细表。url 为分页接口（代理侧 /api/agent/stock_logs，管理员侧 /api/admin/agents/:id/stock_logs）
const AgentStockLogTable = ({ t, url, refreshKey }) => {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);

  const load = async (p = 1) => {
    setLoading(true);
    try {
      const res = await API.get(`${url}?p=${p}&page_size=${PAGE_SIZE}`);
      const { success, message, data } = res.data;
      if (success) {
        setRows(data.items || []);
        setTotal(data.total || 0);
        setPage(p);
      } else showError(message);
    } catch (e) {
      showError(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (url) load(1);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [url, refreshKey]);

  const columns = [
    {
      title: t('时间'),
      dataIndex: 'created_time',
      render: (v) => (v ? timestamp2string(v) : '-'),
    },
    {
      title: t('类型'),
      dataIndex: 'type',
      render: (v) => (
        <Tag color={STOCK_LOG_TYPES[v]?.color}>
          {t(STOCK_LOG_TYPES[v]?.text || '未知')}
        </Tag>
      ),
    },
    {
      title: t('变动'),
      dataIndex: 'change',
      render: (v) => (
        <span
          style={{
            color:
              v >= 0 ? 'var(--semi-color-success)' : 'var(--semi-color-danger)',
          }}
        >
          {v >= 0 ? '+' : '-'}
          {renderQuota(Math.abs(v || 0))}
        </span>
      ),
    },
    {
      title: t('变动后余额'),
      dataIndex: 'balance',
      render: (v) => renderQuota(v || 0),
    },
    { title: t('说明'), dataIndex: 'remark', render: (v) => v || '-' },
  ];

  return (
    <Table
      columns={columns}
      dataSource={rows}
      loading={loading}
      rowKey='id'
      size='small'
      pagination={{
        currentPage: page,
        pageSize: PAGE_SIZE,
        total,
        onPageChange: load,
      }}
      empty={<Empty description={t('暂无余额变动')} />}
    />
  );
};

export default AgentStockLogTable;
