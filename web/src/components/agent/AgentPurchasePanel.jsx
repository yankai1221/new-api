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

import React, { useEffect, useRef, useState } from 'react';
import {
  Button,
  Card,
  Empty,
  Input,
  InputNumber,
  Modal,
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
import {
  PaymentNotice,
  ContactServiceModal,
  PurchaseTierTable,
  discountLabel,
  formatYuan,
} from './AgentProgram';

const { Text } = Typography;
const PAGE_SIZE = 10;

export const PURCHASE_STATUS = {
  1: { text: '待付款', color: 'amber' },
  2: { text: '已入账', color: 'green' },
  3: { text: '已取消', color: 'grey' },
};

// 代理侧：进货（档位、下单、订单列表）
const AgentPurchasePanel = ({ t, program, onChanged }) => {
  const [amount, setAmount] = useState(program?.min_purchase_amount || 500);
  const [remark, setRemark] = useState('');
  const [quote, setQuote] = useState(null);
  const [quoteErr, setQuoteErr] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const timer = useRef(null);

  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);

  const loadOrders = async (p = 1) => {
    setLoading(true);
    try {
      const res = await API.get(
        `/api/agent/purchases?p=${p}&page_size=${PAGE_SIZE}`,
      );
      const { success, message, data } = res.data;
      if (success) {
        setOrders(data.items || []);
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
    loadOrders(1);
  }, []);

  // 金额变化时请求报价（防抖）
  useEffect(() => {
    clearTimeout(timer.current);
    if (!amount || amount <= 0) {
      setQuote(null);
      setQuoteErr('');
      return;
    }
    timer.current = setTimeout(async () => {
      try {
        const res = await API.get(`/api/agent/purchase/quote?amount=${amount}`);
        if (res.data.success) {
          setQuote(res.data.data);
          setQuoteErr('');
        } else {
          setQuote(null);
          setQuoteErr(res.data.message);
        }
      } catch (e) {
        setQuote(null);
      }
    }, 300);
    return () => clearTimeout(timer.current);
  }, [amount]);

  const [contactOpen, setContactOpen] = useState(false);

  const submit = () => {
    if (!quote) {
      showError(quoteErr || t('请输入进货金额'));
      return;
    }
    Modal.confirm({
      title: t('确认提交进货订单'),
      content: (
        <div className='space-y-1'>
          <div>
            {t('进货金额')}：{formatYuan(quote.amount)}
          </div>
          <div>
            {t('折扣')}：{discountLabel(t, quote.discount)}
          </div>
          <div>
            {t('到账额度')}：{renderQuota(quote.quota)}
          </div>
          <Text type='tertiary' className='text-xs'>
            {t(
              '提交后请按缴费方式付款，管理员确认收款后额度进入你的进货余额。',
            )}
          </Text>
        </div>
      ),
      onOk: async () => {
        setSubmitting(true);
        try {
          const res = await API.post('/api/agent/purchases', {
            amount: quote.amount,
            remark,
          });
          if (res.data.success) {
            showSuccess(t('进货订单已提交，请尽快付款'));
            setRemark('');
            if (program?.contact_qrcode) setContactOpen(true);
            loadOrders(1);
          } else showError(res.data.message);
        } catch (e) {
          showError(e.message);
        } finally {
          setSubmitting(false);
        }
      },
    });
  };

  const cancel = (o) => {
    Modal.confirm({
      title: t('取消进货订单'),
      content: t('确定取消这笔 {{amount}} 的进货订单吗？', {
        amount: formatYuan(o.amount),
      }),
      onOk: async () => {
        try {
          const res = await API.post(`/api/agent/purchases/${o.id}/cancel`);
          if (res.data.success) {
            showSuccess(t('已取消'));
            loadOrders(page);
          } else showError(res.data.message);
        } catch (e) {
          showError(e.message);
        }
      },
    });
  };

  const columns = [
    { title: t('订单号'), dataIndex: 'id', width: 80 },
    {
      title: t('提交时间'),
      dataIndex: 'created_time',
      render: (v) => (v ? timestamp2string(v) : '-'),
    },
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
      title: t('备注'),
      render: (_, o) =>
        [o.remark, o.admin_remark].filter(Boolean).join(' / ') || '-',
    },
    {
      title: t('操作'),
      render: (_, o) =>
        o.status === 1 ? (
          <Button
            size='small'
            type='danger'
            theme='borderless'
            onClick={() => cancel(o)}
          >
            {t('取消')}
          </Button>
        ) : null,
    },
  ];

  return (
    <div className='py-2 space-y-3'>
      <Card className='!rounded-xl' title={t('进货折扣（按单笔进货金额）')}>
        <PurchaseTierTable
          t={t}
          tiers={program?.purchase_tiers || []}
          highlightAmount={amount}
        />
        <Text type='tertiary' className='text-xs block mt-2'>
          {t(
            '例：单笔进货 ¥2000 享 8 折，到账额度 = 2000 ÷ 0.8。进货余额用于生成卡密，卡密卖多少钱由你自己定。',
          )}
        </Text>
      </Card>

      <Card className='!rounded-xl' title={t('提交进货')}>
        <div className='flex flex-col md:flex-row gap-3 md:items-end'>
          <div>
            <div className='text-sm mb-1'>{t('进货金额（元）')}</div>
            <InputNumber
              value={amount}
              onChange={(v) => setAmount(Number(v) || 0)}
              min={0}
              step={100}
              precision={2}
              style={{ width: 200 }}
              prefix='¥'
            />
          </div>
          <div className='flex-1'>
            <div className='text-sm mb-1'>
              {t('备注（可选，如付款方式、转账单号）')}
            </div>
            <Input
              value={remark}
              onChange={setRemark}
              maxLength={100}
              showClear
            />
          </div>
          <Button
            theme='solid'
            type='primary'
            loading={submitting}
            onClick={submit}
          >
            {t('提交进货订单')}
          </Button>
        </div>
        <div className='mt-3 text-sm'>
          {quote ? (
            <span>
              {t('折扣')} <b>{discountLabel(t, quote.discount)}</b>，
              {t('到账额度')} <b>{renderQuota(quote.quota)}</b>
            </span>
          ) : (
            <Text type='danger'>{quoteErr}</Text>
          )}
        </div>
        <div className='mt-3'>
          <PaymentNotice
            t={t}
            text={program?.payment_notice}
            program={program}
            contactDescription={t(
              '提交进货订单后请联系客服付款，确认收款后进货额度会自动到账。',
            )}
          />
        </div>
      </Card>

      <ContactServiceModal
        t={t}
        program={program}
        visible={contactOpen}
        onClose={() => setContactOpen(false)}
        description={t(
          '进货订单已提交，请扫码联系客服付款，确认收款后进货额度会自动到账。',
        )}
      />

      <Card className='!rounded-xl' title={t('进货记录')}>
        <Table
          columns={columns}
          dataSource={orders}
          loading={loading}
          rowKey='id'
          size='small'
          pagination={{
            currentPage: page,
            pageSize: PAGE_SIZE,
            total,
            onPageChange: loadOrders,
          }}
          empty={<Empty description={t('暂无进货记录')} />}
        />
      </Card>
    </div>
  );
};

export default AgentPurchasePanel;
