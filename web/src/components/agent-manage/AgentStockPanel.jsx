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

import React, { useState } from 'react';
import {
  Button,
  Card,
  Input,
  InputNumber,
  Modal,
  Typography,
} from '@douyinfe/semi-ui';
import { API, renderQuota, showError, showSuccess } from '../../helpers';
import {
  displayAmountToQuota,
  getQuotaPerUnit,
  quotaToDisplayAmount,
} from '../../helpers/quota';
import AgentStockLogTable from '../agent/AgentStockLogTable';
import { formatYuan } from '../agent/AgentProgram';

const { Text } = Typography;

// 管理员：某代理的进货余额（直接录入进货、手动调整、余额明细）
const AgentStockPanel = ({ t, agent, onChanged }) => {
  const [amount, setAmount] = useState(0);
  const [discount, setDiscount] = useState(null);
  const [remark, setRemark] = useState('');
  const [loading, setLoading] = useState(false);
  const [adjAmount, setAdjAmount] = useState(0);
  const [adjRemark, setAdjRemark] = useState('');
  const [logKey, setLogKey] = useState(0);
  const [stock, setStock] = useState(agent?.stock_quota || 0);

  if (!agent) return null;
  const isApproved = agent.status === 2;

  const directPurchase = () => {
    if (!(amount > 0)) {
      showError(t('请输入进货金额'));
      return;
    }
    Modal.confirm({
      title: t('录入已收款进货'),
      content: t(
        '确认已收到 {{name}} 的进货款 {{amount}}？确认后按{{d}}计算额度并立即入账。',
        {
          name: agent.username,
          amount: formatYuan(amount),
          d: discount
            ? `${parseFloat((discount * 10).toFixed(2))} ${t('折')}`
            : t('档位折扣'),
        },
      ),
      onOk: async () => {
        setLoading(true);
        try {
          const res = await API.post(`/api/admin/agents/${agent.id}/purchase`, {
            amount,
            discount: discount || 0,
            admin_remark: remark,
          });
          if (res.data.success) {
            showSuccess(
              t('已入账 {{q}}', { q: renderQuota(res.data.data.quota) }),
            );
            setStock((s) => s + (res.data.data.quota || 0));
            setAmount(0);
            setRemark('');
            setLogKey((k) => k + 1);
            onChanged && onChanged();
          } else showError(res.data.message);
        } catch (e) {
          showError(e.message);
        } finally {
          setLoading(false);
        }
      },
    });
  };

  const adjust = () => {
    let change = displayAmountToQuota(adjAmount);
    // 余额可能带有界面上看不到的零头（如 49.9956 显示为 50.00）：
    // 扣减额只比余额多出不到 0.01 时，按“扣减全部余额”处理
    if (
      change < 0 &&
      -change > stock &&
      -change - stock < getQuotaPerUnit() * 0.01
    ) {
      change = -stock;
    }
    if (!change) {
      showError(t('请输入调整额度（正数增加，负数减少）'));
      return;
    }
    if (!adjRemark.trim()) {
      showError(t('请填写调整原因'));
      return;
    }
    Modal.confirm({
      title: t('调整进货余额'),
      content: t('确定{{op}} {{q}} 吗？', {
        op: change > 0 ? t('增加') : t('扣减'),
        q: renderQuota(Math.abs(change)),
      }),
      onOk: async () => {
        try {
          const res = await API.post(
            `/api/admin/agents/${agent.id}/stock_adjust`,
            {
              change,
              remark: adjRemark.trim(),
            },
          );
          if (res.data.success) {
            showSuccess(t('已调整'));
            setStock(res.data.data.stock_quota || 0);
            setAdjAmount(0);
            setAdjRemark('');
            setLogKey((k) => k + 1);
            onChanged && onChanged();
          } else showError(res.data.message);
        } catch (e) {
          showError(e.message);
        }
      },
    });
  };

  return (
    <div className='py-2 space-y-3'>
      <Card className='!rounded-xl'>
        <div className='flex items-center gap-6 flex-wrap'>
          <div>
            <Text type='tertiary' className='text-xs'>
              {t('当前进货余额')}
            </Text>
            <div className='text-xl font-semibold'>{renderQuota(stock)}</div>
          </div>
          <div>
            <Text type='tertiary' className='text-xs'>
              {t('实收建站服务费')}
            </Text>
            <div className='text-xl font-semibold'>
              {formatYuan(agent.fee_paid || 0)}
            </div>
          </div>
        </div>
      </Card>

      {isApproved && (
        <Card className='!rounded-xl' title={t('录入已收款进货')}>
          <Text type='tertiary' className='text-xs block mb-2'>
            {t(
              '代理没有在后台下单、直接付款给你时用这里录入。代理自己下的单请在“进货订单”里确认收款。',
            )}
          </Text>
          <div className='flex flex-wrap gap-2 items-end'>
            <div>
              <div className='text-xs mb-1'>{t('进货金额（元）')}</div>
              <InputNumber
                value={amount}
                onChange={(v) => setAmount(Number(v) || 0)}
                min={0}
                precision={2}
                prefix='¥'
                style={{ width: 150 }}
              />
            </div>
            <div>
              <div className='text-xs mb-1'>{t('折扣（留空按档位）')}</div>
              <InputNumber
                value={discount}
                onChange={(v) => setDiscount(v ? Number(v) : null)}
                min={0.6}
                max={1}
                step={0.05}
                precision={2}
                style={{ width: 130 }}
              />
            </div>
            <div className='flex-1 min-w-[160px]'>
              <div className='text-xs mb-1'>{t('备注')}</div>
              <Input value={remark} onChange={setRemark} maxLength={100} />
            </div>
            <Button theme='solid' loading={loading} onClick={directPurchase}>
              {t('入账')}
            </Button>
          </div>
        </Card>
      )}

      <Card className='!rounded-xl' title={t('手动调整余额（纠错用）')}>
        <div className='flex flex-wrap gap-2 items-end'>
          <div>
            <div className='text-xs mb-1'>{t('调整额度（负数为扣减）')}</div>
            <InputNumber
              value={adjAmount}
              onChange={(v) => setAdjAmount(Number(v) || 0)}
              precision={2}
              style={{ width: 160 }}
            />
          </div>
          <div className='flex-1 min-w-[160px]'>
            <div className='text-xs mb-1'>{t('原因（必填）')}</div>
            <Input value={adjRemark} onChange={setAdjRemark} maxLength={100} />
          </div>
          <Button
            disabled={!(stock > 0)}
            onClick={() =>
              setAdjAmount(-Math.round(quotaToDisplayAmount(stock) * 100) / 100)
            }
          >
            {t('填入全部余额')}
          </Button>
          <Button onClick={adjust}>{t('调整')}</Button>
        </div>
      </Card>

      <Card className='!rounded-xl' title={t('余额明细')}>
        <AgentStockLogTable
          t={t}
          url={`/api/admin/agents/${agent.id}/stock_logs`}
          refreshKey={logKey}
        />
      </Card>
    </div>
  );
};

export default AgentStockPanel;
