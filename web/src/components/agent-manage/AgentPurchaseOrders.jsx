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
import {
  Button,
  Empty,
  Input,
  Modal,
  Select,
  Space,
  Table,
  Tag,
  Typography,
} from '@douyinfe/semi-ui';
import {
  API,
  renderQuota,
  showError,
  showSuccess,
  timestamp2string,
} from '../../helpers';
import { PURCHASE_STATUS } from '../agent/AgentPurchasePanel';
import { discountLabel, formatYuan } from '../agent/AgentProgram';

const { Text } = Typography;
const PAGE_SIZE = 10;

// 管理员：进货订单（确认收款 / 取消）
const AgentPurchaseOrders = ({ t, onChanged, onPendingCount }) => {
  const [status, setStatus] = useState(1);
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);

  const load = async (p = 1, st = status) => {
    setLoading(true);
    try {
      const res = await API.get(
        `/api/admin/agents/purchases?status=${st}&p=${p}&page_size=${PAGE_SIZE}`,
      );
      const { success, message, data } = res.data;
      if (success) {
        setRows(data.items || []);
        setTotal(data.total || 0);
        setPage(p);
        if (st === 1 && onPendingCount) onPendingCount(data.total || 0);
      } else showError(message);
    } catch (e) {
      showError(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load(1, status);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [status]);

  const act = (o, action) => {
    let remark = '';
    const isConfirm = action === 'confirm';
    Modal.confirm({
      title: isConfirm ? t('确认收款') : t('取消订单'),
      content: (
        <div className='space-y-2'>
          <div>
            {t('代理')}：<b>{o.agent_username}</b>
          </div>
          <div>
            {t('进货金额')}：<b>{formatYuan(o.amount)}</b>（
            {discountLabel(t, o.discount)}）
          </div>
          <div>
            {t('到账额度')}：<b>{renderQuota(o.quota)}</b>
          </div>
          {isConfirm && (
            <Text type='warning' className='text-xs block'>
              {t(
                '请确认已经实际收到这笔款项，确认后额度立即进入代理的进货余额。',
              )}
            </Text>
          )}
          <Input
            placeholder={t('备注（可选）')}
            onChange={(v) => (remark = v)}
            maxLength={100}
          />
        </div>
      ),
      okText: isConfirm ? t('已收款，入账') : t('取消订单'),
      okButtonProps: isConfirm ? {} : { type: 'danger' },
      onOk: async () => {
        try {
          const res = await API.post(
            `/api/admin/agents/purchases/${o.id}/${action}`,
            {
              admin_remark: remark,
            },
          );
          if (res.data.success) {
            showSuccess(isConfirm ? t('已入账') : t('已取消'));
            load(page, status);
            onChanged && onChanged();
          } else showError(res.data.message);
        } catch (e) {
          showError(e.message);
        }
      },
    });
  };

  const columns = [
    { title: t('订单号'), dataIndex: 'id', width: 80 },
    { title: t('代理'), dataIndex: 'agent_username' },
    { title: t('进货金额'), dataIndex: 'amount', render: (v) => formatYuan(v) },
    {
      title: t('折扣'),
      dataIndex: 'discount',
      render: (v) => discountLabel(t, v),
    },
    {
      title: t('到账额度'),
      dataIndex: 'quota',
      render: (v) => renderQuota(v || 0),
    },
    {
      title: t('状态'),
      dataIndex: 'status',
      render: (v) => (
        <Tag color={PURCHASE_STATUS[v]?.color}>
          {t(PURCHASE_STATUS[v]?.text || '')}
        </Tag>
      ),
    },
    {
      title: t('提交 / 入账时间'),
      render: (_, o) => (
        <div className='text-xs'>
          <div>{o.created_time ? timestamp2string(o.created_time) : '-'}</div>
          {o.paid_time ? <div>{timestamp2string(o.paid_time)}</div> : null}
        </div>
      ),
    },
    {
      title: t('备注'),
      render: (_, o) =>
        [o.remark, o.admin_remark].filter(Boolean).join(' / ') || '-',
    },
    {
      title: t('操作'),
      render: (_, o) =>
        o.status === 1 ? (
          <Space>
            <Button
              size='small'
              theme='solid'
              onClick={() => act(o, 'confirm')}
            >
              {t('确认收款')}
            </Button>
            <Button size='small' type='danger' onClick={() => act(o, 'cancel')}>
              {t('取消')}
            </Button>
          </Space>
        ) : null,
    },
  ];

  return (
    <div className='py-2'>
      <div className='flex gap-2 mb-2 items-center'>
        <Select
          value={status}
          onChange={setStatus}
          style={{ width: 140 }}
          optionList={[
            { label: t('待付款'), value: 1 },
            { label: t('已入账'), value: 2 },
            { label: t('已取消'), value: 3 },
            { label: t('全部'), value: 0 },
          ]}
        />
        <Button onClick={() => load(1, status)}>{t('刷新')}</Button>
      </div>
      <Table
        columns={columns}
        dataSource={rows}
        loading={loading}
        rowKey='id'
        pagination={{
          currentPage: page,
          pageSize: PAGE_SIZE,
          total,
          onPageChange: (p) => load(p, status),
        }}
        empty={<Empty description={t('暂无进货订单')} />}
      />
    </div>
  );
};

export default AgentPurchaseOrders;
